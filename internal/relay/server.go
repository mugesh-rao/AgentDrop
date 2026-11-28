package relay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base32"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/agentdrop/agentdrop/internal/db"
	"github.com/agentdrop/agentdrop/pkg/protocol"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var relayMigrationsFS embed.FS

type Config struct {
	ListenAddr   string
	DatabaseURL  string
	AuthProvider string // clerk | oidc
	ClerkJWKSURL string
	OIDCIssuer   string
	RelayURL     string
}

type Server struct {
	cfg      Config
	pool     *pgxpool.Pool
	httpSrv  *http.Server
	upgrader websocket.Upgrader

	wsMu     sync.RWMutex
	liveSubs map[string]map[*websocket.Conn]struct{} // workspaceID -> conns

	peerMu sync.RWMutex
	peers  map[string]map[string]PeerEndpoint // workspaceID -> deviceID -> endpoints
}

type PeerEndpoint struct {
	DeviceID  string   `json:"device_id"`
	Public    string   `json:"public_addr"`
	Local     []string `json:"local_addrs"`
	UpdatedAt int64    `json:"updated_at"`
}

func New(ctx context.Context, cfg Config) (*Server, error) {
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":8443"
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := migratePostgres(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	s := &Server{
		cfg:      cfg,
		pool:     pool,
		liveSubs: make(map[string]map[*websocket.Conn]struct{}),
		peers:    make(map[string]map[string]PeerEndpoint),
		upgrader: websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/activate", s.handleActivatePage)
	mux.HandleFunc("/v1/auth/device-code", s.handleDeviceCode)
	mux.HandleFunc("/v1/auth/poll", s.handlePollDeviceCode)
	mux.HandleFunc("/v1/auth/authorize-code", s.handleAuthorizeCode)
	mux.HandleFunc("/v1/workspaces", s.handleWorkspaces)
	mux.HandleFunc("/v1/invites", s.handleInvites)
	mux.HandleFunc("/v1/invites/accept", s.handleAcceptInvite)
	mux.HandleFunc("/v1/keys/wrap", s.handleWrappedKeys)
	mux.HandleFunc("/v1/ops/push", s.handleOpsPush)
	mux.HandleFunc("/v1/ops/pull", s.handleOpsPull)
	mux.HandleFunc("/v1/rendezvous", s.handleRendezvous)
	mux.HandleFunc("/v1/live", s.handleLiveWS)

	s.httpSrv = &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return s, nil
}

func migratePostgres(ctx context.Context, pool *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	sub, err := fs.Sub(relayMigrationsFS, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, sub)
	if err != nil {
		return fmt.Errorf("goose pg provider: %w", err)
	}
	_, err = provider.Up(ctx)
	return err
}

func (s *Server) Start() error {
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Close(ctx context.Context) error {
	defer s.pool.Close()
	return s.httpSrv.Shutdown(ctx)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"protocol": protocol.ProtocolVersion,
		"auth":     s.cfg.AuthProvider,
	})
}

func (s *Server) handleActivatePage(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><html><body style="font-family:sans-serif;max-width:460px;margin:48px auto;padding:24px;border:1px solid #e5e7eb;border-radius:12px">
<h2>Sign in to AgentDrop</h2>
<p>Device code: <strong>%s</strong></p>
<p>Auth provider: <code>%s</code></p>
<form method="POST" action="/v1/auth/authorize-code">
  <input type="hidden" name="user_code" value="%s" />
  <label>Email: <input name="email" type="email" required style="width:100%%;padding:8px;margin:6px 0"/></label><br/>
  <label>Name: <input name="name" type="text" required style="width:100%%;padding:8px;margin:6px 0"/></label><br/>
  <button type="submit" style="padding:10px 16px;background:#111;color:#fff;border:0;border-radius:6px;cursor:pointer">Authorize Device</button>
</form></body></html>`, html.EscapeString(code), html.EscapeString(s.cfg.AuthProvider), html.EscapeString(code))
}

func (s *Server) handleDeviceCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	dc := "dc_" + strings.ToLower(strings.TrimRight(base32.StdEncoding.EncodeToString(raw[:]), "="))
	uc := strings.ToUpper(dc[3:7] + "-" + dc[7:11])
	exp := time.Now().Add(10 * time.Minute).UnixMilli()

	_, err := s.pool.Exec(r.Context(),
		`INSERT INTO device_codes(device_code, user_code, status, user_id, expires_at) VALUES ($1, $2, 'pending', NULL, $3)`,
		dc, uc, exp,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	relayURL := strings.TrimSuffix(s.cfg.RelayURL, "/")
	if relayURL == "" {
		relayURL = "http://127.0.0.1" + s.cfg.ListenAddr
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"device_code":      dc,
		"user_code":        uc,
		"verification_url": relayURL + "/activate?code=" + uc,
		"expires_in_sec":   600,
		"interval_sec":     2,
	})
}

func (s *Server) handleAuthorizeCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	uc := r.FormValue("user_code")
	email := strings.TrimSpace(r.FormValue("email"))
	name := strings.TrimSpace(r.FormValue("name"))
	if uc == "" || email == "" {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}
	if name == "" {
		name = strings.Split(email, "@")[0]
	}

	uid := db.NewID(protocol.PrefixUser)
	now := time.Now().UnixMilli()
	var actualUID string
	err := s.pool.QueryRow(r.Context(),
		`INSERT INTO users(id, auth_subject, email, name, created_at) VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT(auth_subject) DO UPDATE SET name=excluded.name RETURNING id`,
		uid, "clerk:"+email, email, name, now,
	).Scan(&actualUID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = s.pool.Exec(r.Context(), `UPDATE device_codes SET status='authorized', user_id=$1 WHERE user_code=$2`, actualUID, uc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<h3>Device authorized. You can close this tab and return to AgentDrop.</h3>")
}

func (s *Server) handlePollDeviceCode(w http.ResponseWriter, r *http.Request) {
	dc := r.URL.Query().Get("device_code")
	var status string
	var uid *string
	var exp int64
	err := s.pool.QueryRow(r.Context(), `SELECT status, user_id, expires_at FROM device_codes WHERE device_code=$1`, dc).
		Scan(&status, &uid, &exp)
	if err != nil {
		http.Error(w, "unknown device_code", http.StatusNotFound)
		return
	}
	if time.Now().UnixMilli() > exp {
		status = "expired"
	}
	resp := map[string]any{"status": status}
	if status == "authorized" && uid != nil {
		var email, name string
		_ = s.pool.QueryRow(r.Context(), `SELECT email, name FROM users WHERE id=$1`, *uid).Scan(&email, &name)
		resp["user_id"] = *uid
		resp["email"] = email
		resp["name"] = name
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID      string `json:"id"`
		NameEnc []byte `json:"name_enc"`
		OwnerID string `json:"owner_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	now := time.Now().UnixMilli()
	_, err := s.pool.Exec(r.Context(),
		`INSERT INTO workspaces(id, name_enc, owner_id, created_at) VALUES ($1, $2, $3, $4) ON CONFLICT(id) DO NOTHING`,
		req.ID, req.NameEnc, req.OwnerID, now,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = s.pool.Exec(r.Context(),
		`INSERT INTO roster(workspace_id, user_id, workspace_role, status) VALUES ($1, $2, 'owner', 'active') ON CONFLICT DO NOTHING`,
		req.ID, req.OwnerID,
	)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleInvites(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		WorkspaceID string   `json:"workspace_id"`
		Email       string   `json:"email"`
		Role        string   `json:"role"`
		Folders     []string `json:"folders"`
		UsesLeft    int      `json:"uses_left"`
		ExpiresAt   int64    `json:"expires_at"`
		CreatedBy   string   `json:"created_by"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	invID := db.NewID(protocol.PrefixInvite)
	code := protocol.InviteKeyPrefix + strings.ToLower(invID[len(protocol.PrefixInvite):len(protocol.PrefixInvite)+12])
	codeHash := sha256.Sum256([]byte(code))
	var emailHash []byte
	if req.Email != "" {
		eh := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(req.Email))))
		emailHash = eh[:]
	}
	if req.UsesLeft <= 0 {
		req.UsesLeft = 1
	}
	if req.ExpiresAt == 0 {
		req.ExpiresAt = time.Now().Add(7 * 24 * time.Hour).UnixMilli()
	}
	foldersJSON, _ := json.Marshal(req.Folders)
	_, err := s.pool.Exec(r.Context(),
		`INSERT INTO invites(id, workspace_id, email_hash, code_hash, role, folders_json, uses_left, expires_at, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		invID, req.WorkspaceID, emailHash, codeHash[:], req.Role, string(foldersJSON), req.UsesLeft, req.ExpiresAt, req.CreatedBy,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"invite_id": invID,
		"code":      code,
		"url":       "agentdrop://join/" + code,
	})
}

func (s *Server) handleAcceptInvite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Code   string `json:"code"`
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	codeHash := sha256.Sum256([]byte(req.Code))
	var invID, wsID, role string
	var usesLeft int
	var exp int64
	err := s.pool.QueryRow(r.Context(),
		`SELECT id, workspace_id, role, uses_left, expires_at FROM invites WHERE code_hash = $1`, codeHash[:],
	).Scan(&invID, &wsID, &role, &usesLeft, &exp)
	if err != nil || usesLeft <= 0 || time.Now().UnixMilli() > exp {
		http.Error(w, "invite invalid or expired", http.StatusNotFound)
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE invites SET uses_left = uses_left - 1 WHERE id = $1`, invID)
	_, _ = s.pool.Exec(r.Context(),
		`INSERT INTO roster(workspace_id, user_id, workspace_role, status) VALUES ($1, $2, 'member', 'waiting_keys')
		 ON CONFLICT(workspace_id, user_id) DO UPDATE SET status='waiting_keys'`,
		wsID, req.UserID,
	)
	s.broadcastNotice(wsID, map[string]any{"type": "member.needs_keys", "user_id": req.UserID})
	writeJSON(w, http.StatusOK, map[string]any{"workspace_id": wsID, "status": "waiting_keys"})
}

func (s *Server) handleWrappedKeys(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			WorkspaceID string `json:"workspace_id"`
			Scope       string `json:"scope"`
			Epoch       int    `json:"epoch"`
			DeviceID    string `json:"device_id"`
			Wrapped     []byte `json:"wrapped"`
			CreatedBy   string `json:"created_by"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, err := s.pool.Exec(r.Context(),
			`INSERT INTO wrapped_keys(workspace_id, scope, epoch, device_id, wrapped, created_by) VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT(workspace_id, scope, epoch, device_id) DO UPDATE SET wrapped=excluded.wrapped`,
			req.WorkspaceID, req.Scope, req.Epoch, req.DeviceID, req.Wrapped, req.CreatedBy,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case http.MethodGet:
		wsID := r.URL.Query().Get("workspace_id")
		devID := r.URL.Query().Get("device_id")
		rows, err := s.pool.Query(r.Context(),
			`SELECT scope, epoch, wrapped FROM wrapped_keys WHERE workspace_id=$1 AND device_id=$2`, wsID, devID,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var scope string
			var epoch int
			var wrapped []byte
			if rows.Scan(&scope, &epoch, &wrapped) == nil {
				out = append(out, map[string]any{"scope": scope, "epoch": epoch, "wrapped": wrapped})
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"keys": out})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleOpsPush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		WorkspaceID string `json:"workspace_id"`
		Ops         []struct {
			OriginDevice string `json:"origin_device"`
			OriginSeq    int64  `json:"origin_seq"`
			Scope        string `json:"scope"`
			EntityKind   string `json:"entity_kind"`
			Envelope     []byte `json:"envelope"`
		} `json:"ops"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	now := time.Now().UnixMilli()
	var seqs []int64
	for _, op := range req.Ops {
		var seq int64
		err := s.pool.QueryRow(r.Context(),
			`INSERT INTO ops(workspace_id, origin_device, origin_seq, scope, entity_kind, size, envelope, received_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT(origin_device, origin_seq) DO UPDATE SET received_at=excluded.received_at
			 RETURNING relay_seq`,
			req.WorkspaceID, op.OriginDevice, op.OriginSeq, op.Scope, op.EntityKind, len(op.Envelope), op.Envelope, now,
		).Scan(&seq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		seqs = append(seqs, seq)
		var inline []byte
		if len(op.Envelope) <= protocol.MaxInlineOpSize {
			inline = op.Envelope
		}
		s.broadcastNotice(req.WorkspaceID, map[string]any{
			"type":         "op",
			"workspace_id": req.WorkspaceID,
			"relay_seq":    seq,
			"inline":       inline,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"relay_seqs": seqs})
}

func (s *Server) handleOpsPull(w http.ResponseWriter, r *http.Request) {
	wsID := r.URL.Query().Get("workspace_id")
	afterSeq := r.URL.Query().Get("after_seq")
	rows, err := s.pool.Query(r.Context(),
		`SELECT relay_seq, origin_device, origin_seq, scope, entity_kind, envelope FROM ops
		 WHERE workspace_id=$1 AND relay_seq > COALESCE(NULLIF($2,'')::bigint, 0)
		 ORDER BY relay_seq ASC LIMIT 256`,
		wsID, afterSeq,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var ops []map[string]any
	for rows.Next() {
		var rseq, oseq int64
		var dev, scope, kind string
		var env []byte
		if rows.Scan(&rseq, &dev, &oseq, &scope, &kind, &env) == nil {
			ops = append(ops, map[string]any{
				"relay_seq": rseq, "origin_device": dev, "origin_seq": oseq,
				"scope": scope, "entity_kind": kind, "envelope": env,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ops": ops})
}

func (s *Server) handleRendezvous(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var ep PeerEndpoint
		wsID := r.URL.Query().Get("workspace_id")
		if err := json.NewDecoder(r.Body).Decode(&ep); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ep.UpdatedAt = time.Now().UnixMilli()
		s.peerMu.Lock()
		if s.peers[wsID] == nil {
			s.peers[wsID] = make(map[string]PeerEndpoint)
		}
		s.peers[wsID][ep.DeviceID] = ep
		var peers []PeerEndpoint
		for _, p := range s.peers[wsID] {
			peers = append(peers, p)
		}
		s.peerMu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"peers": peers})
	default:
		wsID := r.URL.Query().Get("workspace_id")
		s.peerMu.RLock()
		var peers []PeerEndpoint
		for _, p := range s.peers[wsID] {
			peers = append(peers, p)
		}
		s.peerMu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"peers": peers})
	}
}

func (s *Server) handleLiveWS(w http.ResponseWriter, r *http.Request) {
	wsID := r.URL.Query().Get("workspace_id")
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.wsMu.Lock()
	if s.liveSubs[wsID] == nil {
		s.liveSubs[wsID] = make(map[*websocket.Conn]struct{})
	}
	s.liveSubs[wsID][conn] = struct{}{}
	s.wsMu.Unlock()

	defer func() {
		s.wsMu.Lock()
		delete(s.liveSubs[wsID], conn)
		s.wsMu.Unlock()
		_ = conn.Close()
	}()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (s *Server) broadcastNotice(wsID string, payload any) {
	b, _ := json.Marshal(payload)
	s.wsMu.RLock()
	conns := s.liveSubs[wsID]
	for c := range conns {
		_ = c.WriteMessage(websocket.TextMessage, b)
	}
	s.wsMu.RUnlock()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var _ = os.Getenv
