package ydoc

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agentdrop/agentdrop/internal/db"
	"github.com/agentdrop/agentdrop/internal/ydoc/ygo/crdt"
	"github.com/gorilla/websocket"
)

func openDocs(t *testing.T, ids ...string) *sql.DB {
	t.Helper()
	meta, err := db.OpenMetaDB(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { meta.Close() })
	for _, id := range ids {
		execSQL(t, meta, "INSERT INTO docs (id, folder_id, title, md_path, created_by, updated_at, hlc) VALUES (?, 'folder', ?, ?, 'creator', 0, 1)", id, id, id+".md")
	}
	return meta
}

func execSQL(t *testing.T, meta *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := meta.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func countRows(t *testing.T, meta *sql.DB, query string, args ...any) int {
	t.Helper()
	var count int
	if err := meta.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func requireMarkdown(t *testing.T, manager *Manager, meta *sql.DB, id, want string) {
	t.Helper()
	got, err := manager.ExportMarkdown(meta, id)
	if err != nil || got != want {
		t.Fatalf("ExportMarkdown(%q) = %q, %v; want %q", id, got, err, want)
	}
}

func TestMarkdownRoundTripAndModes(t *testing.T) {
	meta := openDocs(t, "notes")
	manager := NewManager()
	requireMarkdown(t, manager, meta, "notes", "")

	lines := []string{
		"# Plan",
		"",
		"Paragraph with **bold and *nested***, *emphasis*, ~~old~~, `code`, and [link](https://example.test \"Title\").",
		"New line with an emoji 🌿 and two spaces for a break\\",
		"continued",
		"",
		"> One quote",
		">",
		"> A second paragraph",
		"",
		"- First",
		"  - Nested",
		"- Second",
		"",
		"3. Three",
		"4. Four",
		"",
		"- [x] Done",
		"- [ ] Pending",
		"",
		"```go",
		"fmt.Println(\"hello\")",
		"```",
		"",
		"| Left | Right |",
		"| :--- | ---: |",
		"| A | B |",
		"",
		"![alt](media.png \"Caption\")",
		"",
		"---",
		"",
		"<div>raw HTML</div>",
		"",
		"Escaped entity \\&amp; and literal A & B.",
	}
	want := strings.Join(lines, "\n")
	if err := manager.ImportMarkdown(meta, "notes", strings.ReplaceAll(want, "\n", "\r\n")+"\r\n", "new"); err != nil {
		t.Fatal(err)
	}
	requireMarkdown(t, NewManager(), meta, "notes", want)

	// Reimporting the same projection is a no-op, including with a fresh manager.
	if err := NewManager().ImportMarkdown(meta, "notes", want, "replace"); err != nil {
		t.Fatal(err)
	}
	if got := countRows(t, meta, "SELECT count(*) FROM doc_updates"); got != 1 {
		t.Fatalf("rows after round-trip import = %d, want 1", got)
	}
	if err := manager.ImportMarkdown(meta, "notes", "Last block.", "append"); err != nil {
		t.Fatal(err)
	}
	requireMarkdown(t, manager, meta, "notes", want+"\n\nLast block.")

	if err := manager.ImportMarkdown(meta, "notes", "", "replace"); err != nil {
		t.Fatal(err)
	}
	requireMarkdown(t, NewManager(), meta, "notes", "")
	if err := manager.ImportMarkdown(meta, "notes", "unknown", "bad-mode"); err == nil {
		t.Fatal("invalid import mode was accepted")
	}
	if err := manager.ImportMarkdown(meta, "notes", "\xff", "append"); err == nil {
		t.Fatal("invalid UTF-8 was accepted")
	}
}

func TestDiffBlocks(t *testing.T) {
	before := "# Intro\n\nA paragraph\nspanning lines.\n\n* a\n* b\n\n```\nold\n```\n\nTail"
	after := "# Intro\n\nA revised paragraph\nspanning lines.\n\n- a\n- b\n\nTail\n\n> New"
	want := []BlockEdit{
		{Start: 1, End: 2, Blocks: []string{"A revised paragraph\nspanning lines."}},
		{Start: 3, End: 4, Blocks: []string{}},
		{Start: 5, End: 5, Blocks: []string{"> New"}},
	}
	if got := DiffBlocks(before, after); !reflect.DeepEqual(got, want) {
		t.Fatalf("DiffBlocks = %#v; want %#v", got, want)
	}
	if got := DiffBlocks("Title\n=====\n\n* item\n", "# Title\n\n- item"); len(got) != 0 {
		t.Fatalf("equivalent Markdown returned edits: %#v", got)
	}
	if got := DiffBlocks("", "> quote\n>\n> another paragraph"); len(got) != 1 || len(got[0].Blocks) != 1 {
		t.Fatalf("quote diff = %#v", got)
	}
}

func TestMarkdownReplacementKeepsUnchangedNodes(t *testing.T) {
	meta := openDocs(t, "anchors")
	manager := NewManager()
	r, release := manager.acquire(meta, "anchors")
	defer release()
	if err := manager.ImportMarkdown(meta, "anchors", "# Heading\n\nFirst\n\nStable\n\nLast", "new"); err != nil {
		t.Fatal(err)
	}
	fragment := r.doc.GetXmlFragment("default")
	before := fragment.Children()
	if err := manager.ImportMarkdown(meta, "anchors", "# Heading\n\nNew\n\nStable\n\n> Quote", "replace"); err != nil {
		t.Fatal(err)
	}
	after := fragment.Children()
	if len(after) != 4 || before[0] != after[0] || before[2] != after[2] ||
		before[1] == after[1] || before[3] == after[3] {
		t.Fatal("replacement did not retain the unchanged top-level Yjs nodes")
	}
	requireMarkdown(t, NewManager(), meta, "anchors", "# Heading\n\nNew\n\nStable\n\n> Quote")
	if got := countRows(t, meta, "SELECT count(*) FROM doc_updates"); got != 2 {
		t.Fatalf("update count = %d, want one update per import", got)
	}
}

func TestMissingAndDeletedDocs(t *testing.T) {
	meta := openDocs(t, "deleted")
	execSQL(t, meta, "UPDATE docs SET deleted_at = 1 WHERE id = 'deleted'")
	manager := NewManager()
	for _, id := range []string{"missing", "deleted"} {
		t.Run(id, func(t *testing.T) {
			if _, err := manager.ExportMarkdown(meta, id); !errors.Is(err, ErrDocNotFound) {
				t.Fatalf("export error = %v", err)
			}
			if err := manager.ImportMarkdown(meta, id, "new", "append"); !errors.Is(err, ErrDocNotFound) {
				t.Fatalf("import error = %v", err)
			}
			res := httptest.NewRecorder()
			manager.ServeWS(res, httptest.NewRequest("GET", "/docs/"+id, nil), meta, id, "dev", "actor")
			if res.Code != http.StatusNotFound {
				t.Fatalf("websocket status = %d, want 404", res.Code)
			}
		})
	}
}

func TestSameDocumentIDInDifferentWorkspaces(t *testing.T) {
	a, b := openDocs(t, "shared-id"), openDocs(t, "shared-id")
	manager := NewManager()
	// Keep the first room loaded while accessing the same ID in the second DB.
	_, release := manager.acquire(a, "shared-id")
	defer release()
	if err := manager.ImportMarkdown(a, "shared-id", "Workspace A", "new"); err != nil {
		t.Fatal(err)
	}
	if err := manager.ImportMarkdown(b, "shared-id", "Workspace B", "new"); err != nil {
		t.Fatal(err)
	}
	requireMarkdown(t, manager, a, "shared-id", "Workspace A")
	requireMarkdown(t, manager, b, "shared-id", "Workspace B")
}

// The endpoint wrapper supplies the identity and token check the daemon
// normally provides before calling ServeWS.
func wsServer(t *testing.T, manager *Manager, meta *sql.DB) string {
	t.Helper()
	var sockets sync.WaitGroup
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		sockets.Add(1)
		defer sockets.Done()
		if req.URL.Query().Get("token") != "session" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		id := strings.TrimPrefix(req.URL.Path, "/docs/")
		manager.ServeWS(w, req, meta, id, req.Header.Get("X-Device"), req.Header.Get("X-Actor"))
	}))
	t.Cleanup(func() {
		server.Close()
		sockets.Wait()
	})
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

func dialDoc(t *testing.T, server, id, device, actor string) *websocket.Conn {
	t.Helper()
	h := http.Header{"X-Device": {device}, "X-Actor": {actor}, "Origin": {"tauri://localhost"}}
	conn, res, err := websocket.DefaultDialer.Dial(server+"/docs/"+id+"?token=session", h)
	if err != nil {
		t.Fatalf("dial: %v (response %#v)", err, res)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func receive(t *testing.T, conn *websocket.Conn) []byte {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	kind, payload, err := conn.ReadMessage()
	if err != nil || kind != websocket.BinaryMessage {
		t.Fatalf("read frame = %d %x %v", kind, payload, err)
	}
	return payload
}

func send(t *testing.T, conn *websocket.Conn, payload []byte) {
	t.Helper()
	if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, payload); err != nil {
		t.Fatal(err)
	}
}

func frame(step byte, update []byte) []byte {
	return append(binary.AppendUvarint([]byte{0, step}, uint64(len(update))), update...)
}

func receiveSync(t *testing.T, conn *websocket.Conn, step byte) []byte {
	t.Helper()
	msg := receive(t, conn)
	if len(msg) < 3 || msg[0] != 0 || msg[1] != step {
		t.Fatalf("wanted sync step %d, got %x", step, msg)
	}
	lenPayload, prefix := binary.Uvarint(msg[2:])
	if prefix <= 0 || lenPayload != uint64(len(msg)-2-prefix) {
		t.Fatalf("invalid frame length: %x", msg)
	}
	return msg[2+prefix:]
}

func applyUpdate(t *testing.T, doc *crdt.Doc, update []byte) {
	t.Helper()
	if err := crdt.ApplyUpdateV1(doc, update, nil); err != nil {
		t.Fatal(err)
	}
}

func TestWebSocketSyncAndMarkdownInterop(t *testing.T) {
	meta := openDocs(t, "room", "other")
	manager := NewManager()
	server := wsServer(t, manager, meta)
	a := dialDoc(t, server, "room", "device-a", "alice")
	b := dialDoc(t, server, "room", "device-b", "bob")
	other := dialDoc(t, server, "other", "device-c", "charlie")
	for _, ws := range []*websocket.Conn{a, b, other} {
		if got := receiveSync(t, ws, 0); !bytes.Equal(got, []byte{0}) {
			t.Fatalf("initial state vector = %x, want empty", got)
		}
	}
	send(t, b, frame(1, []byte{0, 0}))
	send(t, b, frame(0, []byte{0}))
	receiveSync(t, b, 1) // Both frames have been handled in order.
	if got := countRows(t, meta, "SELECT count(*) FROM doc_updates"); got != 1 {
		t.Fatalf("the empty sync step 2 was not stored, row count = %d", got)
	}
	if got := countRows(t, meta, "SELECT updated_at FROM docs WHERE id = 'room'"); got != 0 {
		t.Fatalf("empty sync step 2 changed the document time to %d", got)
	}

	// This Yjs 13 fixture comes from reearth/ygo's heading_para_marks case.
	// The root and bold mark names are encoded using Tiptap's default schema.
	yjsUpdate, err := hex.DecodeString("010a660007010764656661756c74030768656164696e670700660006040066010a476f7665726e616e636528006600056c6576656c017d0187660003097061726167726170680700660d060400660e0668656c6c6f2086661404626f6c64027b7d84661505776f726c6486661a04626f6c64046e756c6c00")
	if err != nil {
		t.Fatal(err)
	}
	send(t, a, frame(1, yjsUpdate)) // Offline state donated through sync step 2.
	if got := receiveSync(t, b, 2); !bytes.Equal(got, yjsUpdate) {
		t.Fatalf("relayed update = %x, want %x", got, yjsUpdate)
	}
	requireMarkdown(t, manager, meta, "room", "# Governance\n\nhello **world**")
	var device, actor string
	var sequence, created int64
	var stored []byte
	err = meta.QueryRow("SELECT origin_device, origin_seq, actor_id, update_bin, created_at FROM doc_updates WHERE doc_id = 'room' AND actor_id = 'alice'").
		Scan(&device, &sequence, &actor, &stored, &created)
	if err != nil || device != "device-a" || actor != "alice" || sequence != 2 || created <= 0 || !bytes.Equal(stored, yjsUpdate) {
		t.Fatalf("persisted update = %q %d %q %x %d, %v", device, sequence, actor, stored, created, err)
	}

	replica := crdt.New(crdt.WithClientID(900))
	applyUpdate(t, replica, yjsUpdate)
	send(t, a, frame(0, crdt.EncodeStateVectorV1(replica)))
	if response := receiveSync(t, a, 1); !bytes.Equal(response, []byte{0, 0}) {
		t.Fatalf("up-to-date peer received missing state: %x", response)
	}
	send(t, other, frame(0, []byte{0}))
	if response := receiveSync(t, other, 1); !bytes.Equal(response, []byte{0, 0}) {
		t.Fatalf("other room got shared state: %x", response)
	}

	if err := manager.ImportMarkdown(meta, "room", "Last line", "append"); err != nil {
		t.Fatal(err)
	}
	applyUpdate(t, replica, receiveSync(t, a, 2))
	_ = receiveSync(t, b, 2)
	if got := replica.GetXmlFragment("default").ToXML(); !strings.Contains(got, "<paragraph>Last line</paragraph>") {
		t.Fatalf("markdown import did not sync to the editor fragment: %s", got)
	}

	// The client edits a field it already holds, then another client reconnects
	// with an older vector and gets precisely the missing state.
	base := crdt.EncodeStateVectorV1(replica)
	baseState := crdt.EncodeStateAsUpdateV1(replica, nil)
	edit := replica.GetText("extra")
	replica.Transact(func(txn *crdt.Transaction) { edit.Insert(txn, 0, "offline 🌿", nil) })
	update := crdt.EncodeStateAsUpdateV1(replica, mustVector(t, base))
	send(t, b, frame(2, update))
	if got := receiveSync(t, a, 2); !bytes.Equal(got, update) {
		t.Fatalf("incremental relay = %x, want %x", got, update)
	}

	fresh := dialDoc(t, wsServer(t, NewManager(), meta), "room", "device-c", "charlie")
	if got := mustVector(t, receiveSync(t, fresh, 0)); got[900] == 0 {
		t.Fatalf("reloaded vector did not include the last writer: %v", got)
	}
	send(t, fresh, frame(0, base))
	old := crdt.New()
	applyUpdate(t, old, baseState)
	applyUpdate(t, old, receiveSync(t, fresh, 1))
	if got := old.GetText("extra").ToString(); got != "offline 🌿" {
		t.Fatalf("reconnected replica = %q", got)
	}
}

func mustVector(t *testing.T, data []byte) crdt.StateVector {
	t.Helper()
	sv, err := crdt.DecodeStateVectorV1(data)
	if err != nil {
		t.Fatal(err)
	}
	return sv
}

func TestWebSocketAwareness(t *testing.T) {
	meta := openDocs(t, "presence", "another")
	server := wsServer(t, NewManager(), meta)
	a := dialDoc(t, server, "presence", "dev-a", "alice")
	b := dialDoc(t, server, "presence", "dev-b", "bob")
	other := dialDoc(t, server, "another", "dev-c", "carol")
	for _, conn := range []*websocket.Conn{a, b, other} {
		receiveSync(t, conn, 0)
	}

	state := []byte("{\"user\":{\"name\":\"Alice\"},\"cursor\":{\"anchor\":1,\"head\":3}}")
	present := presenceFrame(1324, 3, state)
	send(t, a, present)
	for _, conn := range []*websocket.Conn{a, b} {
		if got := receive(t, conn); !bytes.Equal(got, present) {
			t.Fatalf("awareness update = %x, want %x", got, present)
		}
	}
	send(t, other, []byte{3})
	if got := receive(t, other); !bytes.Equal(got, []byte{1, 1, 0}) {
		t.Fatalf("awareness crossed rooms: %x", got)
	}

	newPeer := dialDoc(t, server, "presence", "dev-d", "dan")
	receiveSync(t, newPeer, 0)
	if got := receive(t, newPeer); !bytes.Equal(got, present) {
		t.Fatalf("initial awareness = %x, want %x", got, present)
	}
	send(t, b, presenceFrame(1324, 2, []byte("{\"cursor\":9}")))
	send(t, b, []byte{3})
	if got := receive(t, b); !bytes.Equal(got, present) {
		t.Fatalf("awareness query returned stale state: %x", got)
	}

	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	for _, conn := range []*websocket.Conn{b, newPeer} {
		if got, want := receive(t, conn), presenceFrame(1324, 3, []byte("null")); !bytes.Equal(got, want) {
			t.Fatalf("disconnect awareness = %x, want %x", got, want)
		}
	}
	send(t, b, []byte{3})
	if got := receive(t, b); !bytes.Equal(got, []byte{1, 1, 0}) {
		t.Fatalf("removed awareness still present: %x", got)
	}
	if count := countRows(t, meta, "SELECT count(*) FROM doc_updates"); count != 0 {
		t.Fatalf("presence created %d doc_updates rows", count)
	}
}

func presenceFrame(id, clock uint64, state []byte) []byte {
	data := binary.AppendUvarint([]byte{1}, id)
	data = binary.AppendUvarint(data, clock)
	data = append(binary.AppendUvarint(data, uint64(len(state))), state...)
	return append(binary.AppendUvarint([]byte{1}, uint64(len(data))), data...)
}

func TestExpiredAwarenessKeepsClock(t *testing.T) {
	now := time.Now()
	r := &room{presence: map[uint64]presence{
		1: {id: 1, clock: 5, state: []byte("{}"), expiresAt: now},
		2: {id: 2, clock: 3, state: []byte("{}"), expiresAt: now.Add(time.Second)},
	}}
	r.expirePresence(now)
	if got := r.activePresence(); len(got) != 1 || got[0].id != 2 {
		t.Fatalf("awareness after expiration = %v", got)
	}
	apply := func(clock uint64) {
		t.Helper()
		// Skip the outer message kind and length bytes for this short frame.
		if err := r.applyPresence(nil, presenceFrame(1, clock, []byte("{}"))[2:]); err != nil {
			t.Fatal(err)
		}
	}
	apply(5)
	if r.presence[1].state != nil {
		t.Fatal("an expired state was revived at the same clock")
	}
	apply(6)
	if r.presence[1].state == nil {
		t.Fatal("a newer state was not accepted")
	}
}

func TestWebSocketRejectsInvalidFramesAndOrigins(t *testing.T) {
	meta := openDocs(t, "valid")
	server := wsServer(t, NewManager(), meta)
	for _, tc := range []struct {
		name   string
		params string
		origin string
		status int
	}{
		{"token", "", "", http.StatusUnauthorized},
		{"origin", "?token=session", "http://unexpected.example", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, res, err := websocket.DefaultDialer.Dial(server+"/docs/valid"+tc.params, http.Header{"Origin": {tc.origin}})
			if conn != nil {
				conn.Close()
			}
			if err == nil || res == nil || res.StatusCode != tc.status {
				t.Fatalf("dial response = %#v, %v, want status %d", res, err, tc.status)
			}
			res.Body.Close()
		})
	}
	for _, tc := range []struct {
		name    string
		payload []byte
	}{
		{"truncated envelope", []byte{0, 2, 3, 0, 0}},
		{"invalid state vector", frame(0, []byte{1})},
		{"invalid update", frame(2, []byte{1})},
		{"invalid awareness", presenceFrame(1, 1, []byte("{"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn := dialDoc(t, server, "valid", "device", "actor")
			receiveSync(t, conn, 0)
			send(t, conn, tc.payload)
			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseProtocolError) {
				t.Fatalf("read error = %v, want protocol close", err)
			}
		})
	}
	if count := countRows(t, meta, "SELECT count(*) FROM doc_updates"); count != 0 {
		t.Fatalf("invalid frames created %d doc_updates rows", count)
	}
}

func writeRoom(t *testing.T, r *room, update []byte) error {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.handleMessage(t.Context(), nil, frame(2, update), "writer", "editor")
}

func TestCompactAtUpdateCountAndRestorePending(t *testing.T) {
	meta := openDocs(t, "count")
	source := crdt.New(crdt.WithClientID(77))
	value := source.GetText("text")
	source.Transact(func(txn *crdt.Transaction) { value.Insert(txn, 0, "first", nil) })
	first := crdt.EncodeStateAsUpdateV1(source, nil)
	base := mustVector(t, crdt.EncodeStateVectorV1(source))
	source.Transact(func(txn *crdt.Transaction) { value.Insert(txn, 5, " second", nil) })
	second := crdt.EncodeStateAsUpdateV1(source, base)

	r, release := NewManager().acquire(meta, "count")
	for i := 1; i < 500; i++ {
		if err := writeRoom(t, r, []byte{0, 0}); err != nil {
			t.Fatal(err)
		}
	}
	if got := countRows(t, meta, "SELECT count(*) FROM doc_snapshots"); got != 0 {
		t.Fatalf("compacted after 499 updates")
	}
	execSQL(t, meta, "CREATE TRIGGER fail_compaction BEFORE INSERT ON doc_snapshots BEGIN SELECT RAISE(ABORT, 'snapshot failed'); END")
	if err := writeRoom(t, r, second); err == nil {
		t.Fatal("expected compaction to fail")
	}
	if got := countRows(t, meta, "SELECT count(*) FROM doc_updates"); got != 499 {
		t.Fatalf("failed compaction left %d rows, want 499", got)
	}
	if r.doc != nil {
		t.Fatal("failed compaction left uncommitted in-memory state")
	}
	execSQL(t, meta, "DROP TRIGGER fail_compaction")
	if err := writeRoom(t, r, second); err != nil {
		t.Fatal(err)
	}
	release()
	var version int64
	var update, sv []byte
	err := meta.QueryRow("SELECT version, state_bin, state_vector FROM doc_snapshots WHERE doc_id = 'count'").
		Scan(&version, &update, &sv)
	if err != nil || version != 500 || !bytes.Equal(sv, []byte{0}) || bytes.Equal(update, []byte{0, 0}) {
		t.Fatalf("snapshot = %d %x %x %v; expected preserved parked update", version, update, sv, err)
	}
	if got := countRows(t, meta, "SELECT count(*) FROM doc_updates"); got != 0 {
		t.Fatalf("compacted log has %d rows", got)
	}

	r, release = NewManager().acquire(meta, "count")
	defer release()
	if err := writeRoom(t, r, first); err != nil {
		t.Fatal(err)
	}
	if got := r.doc.GetText("text").ToString(); got != "first second" {
		t.Fatalf("pending update lost during compaction and restart: %q", got)
	}
	if got := countRows(t, meta, "SELECT origin_seq FROM doc_updates"); got != 501 {
		t.Fatalf("sequence after compaction = %d, want 501", got)
	}
}

func TestCompactAtByteThresholdAndReloadSnapshotPlusTail(t *testing.T) {
	meta := openDocs(t, "size")
	r, release := NewManager().acquire(meta, "size")
	// Each image is a separate Tiptap XML node, to exercise XML replay too.
	source := crdt.New(crdt.WithClientID(81))
	root := source.GetXmlFragment("default")
	payload := strings.Repeat("A", (1<<20)/2)
	insertImage := func(src string) []byte {
		var delta []byte
		unsubscribe := source.OnUpdate(func(update []byte, _ any) { delta = update })
		source.Transact(func(txn *crdt.Transaction) {
			elem := crdt.NewYXmlElement("image")
			elem.SetAttributeValue(nil, "src", src)
			root.InsertElement(txn, root.Len(), elem)
		})
		unsubscribe()
		return delta
	}
	for i := range 2 {
		if err := writeRoom(t, r, insertImage(payload)); err != nil {
			t.Fatal(err)
		}
		if got := countRows(t, meta, "SELECT count(*) FROM doc_snapshots"); got != i {
			t.Fatalf("snapshot count after %d updates = %d, want %d", i+1, got, i)
		}
	}
	var state, vector []byte
	err := meta.QueryRow("SELECT state_bin, state_vector FROM doc_snapshots WHERE doc_id = 'size'").
		Scan(&state, &vector)
	if err != nil || !bytes.Equal(vector, crdt.EncodeStateVectorV1(source)) {
		t.Fatalf("snapshot vector %x, err %v", vector, err)
	}
	recovered := crdt.New()
	applyUpdate(t, recovered, state)
	if got := recovered.GetXmlFragment("default").Len(); got != 2 {
		t.Fatalf("snapshot child count = %d, want 2", got)
	}
	if err := writeRoom(t, r, insertImage("tail.png")); err != nil {
		t.Fatal(err)
	}
	release()
	if got := countRows(t, meta, "SELECT origin_seq FROM doc_updates"); got != 3 {
		t.Fatalf("sequence after byte compaction = %d, want 3", got)
	}
	image := "![](" + payload + ")"
	want := image + "\n\n" + image + "\n\n![](tail.png)"
	requireMarkdown(t, NewManager(), meta, "size", want)
}
