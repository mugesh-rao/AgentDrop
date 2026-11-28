package ydoc

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agentdrop/agentdrop/internal/ydoc/ygo/crdt"
	"github.com/gorilla/websocket"
)

const (
	messageSync           = 0
	messageAwareness      = 1
	messageQueryAwareness = 3

	syncStep1  = 0
	syncStep2  = 1
	syncUpdate = 2

	maxMessageSize = 32 << 20
	writeTimeout   = 10 * time.Second
	pongTimeout    = 60 * time.Second
	pingInterval   = 15 * time.Second
	presenceTTL    = 30 * time.Second
)

var errProtocol = errors.New("invalid Yjs message")

var upgrader = websocket.Upgrader{
	HandshakeTimeout: writeTimeout,
	CheckOrigin: func(r *http.Request) bool {
		switch r.Header.Get("Origin") {
		case "", "tauri://localhost", "http://tauri.localhost", "https://tauri.localhost",
			"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:3030", "http://127.0.0.1:3030":
			return true
		default:
			origin, err := url.Parse(r.Header.Get("Origin"))
			return err == nil && (origin.Scheme == "http" || origin.Scheme == "https") &&
				strings.EqualFold(origin.Host, r.Host)
		}
	},
}

type peer struct {
	conn *websocket.Conn
	send chan []byte
}

// ServeWS handles an authenticated /docs/<docID>?token=... request. The
// daemon's HTTP middleware validates the token before calling this method.
// device and actor identify the authenticated origin of persisted updates.
func (m *Manager) ServeWS(w http.ResponseWriter, req *http.Request, db *sql.DB, docID, device, actor string) {
	if docID == "" || strings.Contains(docID, "/") {
		http.Error(w, "invalid document ID", http.StatusBadRequest)
		return
	}
	ctx := req.Context()
	r, release := m.acquire(db, docID)
	defer release()

	if err := checkDoc(ctx, db, docID); err != nil {
		if errors.Is(err, ErrDocNotFound) {
			http.Error(w, "document not found", http.StatusNotFound)
		} else {
			http.Error(w, "could not open document", http.StatusInternalServerError)
		}
		return
	}
	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	p := &peer{conn: conn, send: make(chan []byte, 64)}
	conn.SetReadLimit(maxMessageSize)
	_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(pongTimeout)) })

	r.mu.Lock()
	if err := r.load(ctx); err != nil {
		r.mu.Unlock()
		p.close(websocket.CloseInternalServerErr, "could not load document")
		return
	}
	r.expirePresence(time.Now())
	r.peers[p] = struct{}{}
	p.enqueue(syncMessage(syncStep1, crdt.EncodeStateVectorV1(r.doc)))
	if states := r.activePresence(); len(states) > 0 {
		p.enqueue(awarenessMessage(states))
	}
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.peers, p)
		close(p.send)
		r.removePresence(p)
	}()
	go p.write(r)

	for {
		kind, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if kind != websocket.BinaryMessage {
			p.close(websocket.CloseUnsupportedData, "expected binary Yjs message")
			return
		}
		r.mu.Lock()
		err = r.handleMessage(ctx, p, msg, device, actor)
		r.mu.Unlock()
		switch {
		case errors.Is(err, errProtocol):
			p.close(websocket.CloseProtocolError, "invalid Yjs message")
			return
		case err != nil:
			p.close(websocket.CloseInternalServerErr, "could not sync document")
			return
		}
	}
}

func (p *peer) enqueue(msg []byte) {
	select {
	case p.send <- msg:
	default:
		// Disconnect a lagging client so it can reconnect and use state-vector sync.
		_ = p.conn.Close()
	}
}

func (p *peer) write(r *room) {
	defer p.conn.Close()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case msg, ok := <-p.send:
			if !ok {
				return
			}
			_ = p.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := p.conn.WriteMessage(websocket.BinaryMessage, msg); err != nil {
				return
			}
		case <-ping.C:
			r.mu.Lock()
			r.expirePresence(time.Now())
			r.mu.Unlock()
			if err := p.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout)); err != nil {
				return
			}
		}
	}
}

func (p *peer) close(code int, message string) {
	_ = p.conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, message), time.Now().Add(writeTimeout))
}

func (r *room) broadcast(except *peer, msg []byte) {
	for p := range r.peers {
		if p != except {
			p.enqueue(msg)
		}
	}
}

func (r *room) handleMessage(ctx context.Context, p *peer, msg []byte, device, actor string) error {
	d := decoder{b: msg}
	kind := d.uint()
	if d.err {
		return errProtocol
	}
	switch kind {
	case messageSync:
		step, payload := d.uint(), d.bytes()
		if !d.done() {
			return errProtocol
		}
		if err := r.load(ctx); err != nil {
			return err
		}
		switch step {
		case syncStep1:
			sv, err := crdt.DecodeStateVectorV1(payload)
			if err != nil {
				return errProtocol
			}
			p.enqueue(syncMessage(syncStep2, crdt.EncodeStateAsUpdateV1(r.doc, sv)))
		case syncStep2, syncUpdate:
			_, held, err := crdt.ApplyUpdateV1Held(r.doc, payload, p)
			if err != nil {
				// The decoder can reject an update after integrating some of it.
				r.doc = nil
				return errProtocol
			}
			if err := r.persist(ctx, device, actor, payload, !held); err != nil {
				return err
			}
			if !held {
				r.broadcast(p, syncMessage(syncUpdate, payload))
			}
		default:
			return errProtocol
		}
	case messageAwareness:
		payload := d.bytes()
		if !d.done() {
			return errProtocol
		}
		return r.applyPresence(p, payload)
	case messageQueryAwareness:
		if !d.done() {
			return errProtocol
		}
		r.expirePresence(time.Now())
		p.enqueue(awarenessMessage(r.activePresence()))
	}
	return nil
}

type decoder struct {
	b   []byte
	err bool
}

func (d *decoder) uint() uint64 {
	n, used := binary.Uvarint(d.b)
	if used <= 0 || n > 1<<53-1 {
		d.err = true
		return 0
	}
	d.b = d.b[used:]
	return n
}

func (d *decoder) bytes() []byte {
	n := d.uint()
	if n > uint64(len(d.b)) || d.err {
		d.err = true
		return nil
	}
	b := d.b[:n]
	d.b = d.b[n:]
	return b
}

func (d *decoder) done() bool { return !d.err && len(d.b) == 0 }

func appendBytes(b, data []byte) []byte {
	return append(binary.AppendUvarint(b, uint64(len(data))), data...)
}

func syncMessage(step byte, payload []byte) []byte {
	return appendBytes([]byte{messageSync, step}, payload)
}

type presence struct {
	id        uint64
	clock     uint64
	state     []byte // nil is the tombstone retained for its clock
	owner     *peer
	expiresAt time.Time
}

func awarenessMessage(states []presence) []byte {
	data := binary.AppendUvarint(nil, uint64(len(states)))
	for _, state := range states {
		data = binary.AppendUvarint(data, state.id)
		data = binary.AppendUvarint(data, state.clock)
		if state.state == nil {
			data = appendBytes(data, []byte("null"))
		} else {
			data = appendBytes(data, state.state)
		}
	}
	return appendBytes([]byte{messageAwareness}, data)
}

func (r *room) activePresence() []presence {
	var states []presence
	for _, state := range r.presence {
		if state.state != nil {
			states = append(states, state)
		}
	}
	slices.SortFunc(states, func(a, b presence) int { return cmp.Compare(a.id, b.id) })
	return states
}

func (r *room) applyPresence(p *peer, payload []byte) error {
	d := decoder{b: payload}
	n := d.uint()
	if n > uint64(len(d.b)/3) {
		return errProtocol
	}
	states := make([]presence, 0, n)
	for range n {
		id, clock, raw := d.uint(), d.uint(), d.bytes()
		if !utf8.Valid(raw) || !json.Valid(raw) {
			return errProtocol
		}
		state := presence{id: id, clock: clock, state: raw, owner: p}
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			state.state, state.owner = nil, nil
		}
		states = append(states, state)
	}
	if !d.done() {
		return errProtocol
	}
	changed := states[:0]
	expiresAt := time.Now().Add(presenceTTL)
	for _, state := range states {
		old, exists := r.presence[state.id]
		if !exists || state.clock > old.clock ||
			(state.clock == old.clock && old.state != nil && state.state == nil) {
			if old.owner != nil && state.state != nil {
				// y-websocket tabs can relay each other's presence via BroadcastChannel.
				state.owner = old.owner
			}
			state.expiresAt = expiresAt
			state.state = bytes.Clone(state.state)
			r.presence[state.id] = state
			changed = append(changed, state)
		}
	}
	if len(changed) > 0 {
		// Echo awareness as y-websocket does. A lone client uses these messages
		// to detect that the server is still reachable.
		r.broadcast(nil, awarenessMessage(changed))
	}
	return nil
}

func (r *room) removePresence(p *peer) {
	r.clearPresence(func(state presence) bool { return state.owner == p })
}

func (r *room) expirePresence(now time.Time) {
	if now.Before(r.nextPresenceSweep) {
		return
	}
	r.nextPresenceSweep = now.Add(time.Second)
	r.clearPresence(func(state presence) bool { return !now.Before(state.expiresAt) })
}

func (r *room) clearPresence(match func(presence) bool) {
	var removed []presence
	for id, state := range r.presence {
		if state.state != nil && match(state) {
			state.state, state.owner = nil, nil
			r.presence[id] = state
			removed = append(removed, state)
		}
	}
	if len(removed) > 0 {
		r.broadcast(nil, awarenessMessage(removed))
	}
}
