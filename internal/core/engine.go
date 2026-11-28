package core

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/guard"
	"github.com/agentdrop/agentdrop/internal/storage/chunk"
	"github.com/agentdrop/agentdrop/internal/storage/crypt"
	"github.com/agentdrop/agentdrop/internal/sync/oplog"
	"github.com/agentdrop/agentdrop/pkg/protocol"
	"github.com/zalando/go-keyring"
	"google.golang.org/protobuf/proto"
)

const keyringService = "co.agentdrop.desktop"

// WorkspaceHandle holds the open SQLite handle, chunk store, event bus, and
// unwrapped key ring for one workspace.
type WorkspaceHandle struct {
	ID         string
	Name       string
	OwnerID    string
	Plan       string
	CreatedAt  int64
	Dir        string
	DB         *sql.DB
	Chunks     *chunk.Store
	Bus        *EventBus
	HLC        *oplog.HLC
	mu         sync.RWMutex
	keys       map[string]crypt.Key // "ws" or folderID -> unwrapped key
	originSeq  uint64
}

// Engine is the single write path for all daemon operations (UI, fsync, MCP, ACP).
type Engine struct {
	dataDir    string
	daemonDB   *sql.DB
	deviceID   string
	userID     string
	userName   string
	userEmail  string
	deviceKeys crypt.DeviceKeypair
	breaker    *guard.CircuitBreaker

	mu         sync.RWMutex
	workspaces map[string]*WorkspaceHandle
	activeWSID string
	relayOnline bool
}

// Open initializes the daemon database, loads or generates the device identity,
// opens all registered workspaces, and ensures a default local workspace exists
// so first-run desktop UX works immediately offline or before sign-in.
func Open(dataDir string) (*Engine, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir data dir: %w", err)
	}
	ddb, err := db.OpenDaemonDB(dataDir)
	if err != nil {
		return nil, err
	}

	e := &Engine{
		dataDir:    dataDir,
		daemonDB:   ddb,
		breaker:    guard.NewCircuitBreaker(),
		workspaces: make(map[string]*WorkspaceHandle),
	}

	if err := e.loadOrInitIdentity(); err != nil {
		_ = ddb.Close()
		return nil, err
	}
	if err := e.loadWorkspaces(); err != nil {
		_ = ddb.Close()
		return nil, err
	}
	if len(e.workspaces) == 0 {
		if _, err := e.CreateWorkspace(context.Background(), "Studio North", ""); err != nil {
			_ = ddb.Close()
			return nil, fmt.Errorf("create default workspace: %w", err)
		}
	}
	return e, nil
}

func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, ws := range e.workspaces {
		_ = ws.DB.Close()
	}
	return e.daemonDB.Close()
}

func (e *Engine) DataDir() string   { return e.dataDir }
func (e *Engine) DeviceID() string  { return e.deviceID }
func (e *Engine) UserID() string    { return e.userID }
func (e *Engine) UserName() string  { return e.userName }
func (e *Engine) UserEmail() string { return e.userEmail }

func (e *Engine) loadOrInitIdentity() error {
	var devID, keychainRef string
	var signPub, boxPub []byte
	err := e.daemonDB.QueryRow(`SELECT id, sign_pub, box_pub, keychain_ref FROM device LIMIT 1`).
		Scan(&devID, &signPub, &boxPub, &keychainRef)

	if err == sql.ErrNoRows {
		kp, kerr := crypt.GenerateDeviceKeypair()
		if kerr != nil {
			return kerr
		}
		devID = db.NewID(protocol.PrefixDevice)
		host, _ := os.Hostname()
		if host == "" {
			host = "Workstation"
		}
		keychainRef = "device_keys_" + devID
		if err := storeKeypairSecret(keychainRef, kp); err != nil {
			// Fallback: keep keys in device_settings only if OS keychain is unavailable (headless CI).
			_ = e.setDeviceSetting("fallback_keys_"+devID, encodeKeypair(kp))
		}
		now := time.Now().UnixMilli()
		_, err = e.daemonDB.Exec(
			`INSERT INTO device(id, account_id, name, platform, sign_pub, box_pub, keychain_ref, created_at) VALUES (?, NULL, ?, ?, ?, ?, ?, ?)`,
			devID, host, runtime.GOOS, []byte(kp.SigningPublicKey), kp.BoxPublicKey[:], keychainRef, now,
		)
		if err != nil {
			return fmt.Errorf("insert device: %w", err)
		}
		e.deviceID = devID
		e.deviceKeys = kp
	} else if err != nil {
		return fmt.Errorf("query device: %w", err)
	} else {
		e.deviceID = devID
		kp, kerr := loadKeypairSecret(keychainRef)
		if kerr != nil {
			raw := e.getDeviceSetting("fallback_keys_"+devID, "")
			if raw != "" {
				kp, kerr = decodeKeypair(raw)
			}
		}
		if kerr != nil {
			// Regenerate if keychain entry was wiped on a dev machine.
			kp, err = crypt.GenerateDeviceKeypair()
			if err != nil {
				return err
			}
		}
		e.deviceKeys = kp
	}

	var accUserID, accName, accEmail sql.NullString
	err = e.daemonDB.QueryRow(`SELECT user_id, user_name, user_email FROM accounts LIMIT 1`).
		Scan(&accUserID, &accName, &accEmail)
	if err == nil && accUserID.Valid {
		e.userID = accUserID.String
		e.userName = accName.String
		e.userEmail = accEmail.String
	} else {
		e.userID = "usr_local"
		e.userName = "Local Owner"
		e.userEmail = "owner@agentdrop.local"
	}
	return nil
}

type serializedKeypair struct {
	SignPub []byte `json:"sp"`
	SignSec []byte `json:"ss"`
	BoxPub  []byte `json:"bp"`
	BoxSec  []byte `json:"bs"`
}

func encodeKeypair(kp crypt.DeviceKeypair) string {
	b, _ := json.Marshal(serializedKeypair{
		SignPub: kp.SigningPublicKey,
		SignSec: kp.SigningPrivateKey,
		BoxPub:  kp.BoxPublicKey[:],
		BoxSec:  kp.BoxPrivateKey[:],
	})
	return base64.StdEncoding.EncodeToString(b)
}

func decodeKeypair(raw string) (crypt.DeviceKeypair, error) {
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return crypt.DeviceKeypair{}, err
	}
	var sk serializedKeypair
	if err := json.Unmarshal(b, &sk); err != nil {
		return crypt.DeviceKeypair{}, err
	}
	var kp crypt.DeviceKeypair
	kp.SigningPublicKey = sk.SignPub
	kp.SigningPrivateKey = sk.SignSec
	copy(kp.BoxPublicKey[:], sk.BoxPub)
	copy(kp.BoxPrivateKey[:], sk.BoxSec)
	return kp, nil
}

func storeKeypairSecret(ref string, kp crypt.DeviceKeypair) error {
	return keyring.Set(keyringService, ref, encodeKeypair(kp))
}

func loadKeypairSecret(ref string) (crypt.DeviceKeypair, error) {
	raw, err := keyring.Get(keyringService, ref)
	if err != nil {
		return crypt.DeviceKeypair{}, err
	}
	return decodeKeypair(raw)
}

func (e *Engine) loadWorkspaces() error {
	rows, err := e.daemonDB.Query(`SELECT id, name, owner_id, db_path, plan, is_active, created_at FROM workspaces ORDER BY created_at ASC`)
	if err != nil {
		return fmt.Errorf("query workspaces: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, name, ownerID, dbPath, plan string
		var isActive int
		var createdAt int64
		if err := rows.Scan(&id, &name, &ownerID, &dbPath, &plan, &isActive, &createdAt); err != nil {
			return err
		}
		ws, err := e.openWorkspaceHandle(id, name, ownerID, plan, dbPath, createdAt)
		if err != nil {
			return err
		}
		e.workspaces[id] = ws
		if isActive == 1 || e.activeWSID == "" {
			e.activeWSID = id
		}
	}
	return rows.Err()
}

func (e *Engine) openWorkspaceHandle(id, name, ownerID, plan, dbPath string, createdAt int64) (*WorkspaceHandle, error) {
	mdb, err := db.OpenMetaDB(dbPath)
	if err != nil {
		return nil, err
	}
	wsDir := filepath.Dir(dbPath)
	cs, err := chunk.NewStore(filepath.Join(wsDir, "chunks"), filepath.Join(wsDir, "tmp"))
	if err != nil {
		_ = mdb.Close()
		return nil, err
	}
	var maxSeq sql.NullInt64
	_ = mdb.QueryRow(`SELECT MAX(origin_seq) FROM ops WHERE origin_device = ?`, e.deviceID).Scan(&maxSeq)

	ws := &WorkspaceHandle{
		ID:        id,
		Name:      name,
		OwnerID:   ownerID,
		Plan:      plan,
		CreatedAt: createdAt,
		Dir:       wsDir,
		DB:        mdb,
		Chunks:    cs,
		Bus:       NewEventBus(),
		HLC:       oplog.NewHLC(),
		keys:      make(map[string]crypt.Key),
		originSeq: uint64(maxSeq.Int64),
	}
	_ = e.loadWrappedKeys(ws)
	return ws, nil
}

func (e *Engine) loadWrappedKeys(ws *WorkspaceHandle) error {
	rows, err := ws.DB.Query(`SELECT scope, wrapped FROM keys ORDER BY epoch ASC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	ws.mu.Lock()
	defer ws.mu.Unlock()
	for rows.Next() {
		var scope string
		var wrapped []byte
		if err := rows.Scan(&scope, &wrapped); err != nil {
			continue
		}
		if k, err := crypt.UnwrapKey(e.deviceKeys.BoxPublicKey, e.deviceKeys.BoxPrivateKey, wrapped); err == nil {
			ws.keys[scope] = k
		}
	}
	return rows.Err()
}

func (e *Engine) Workspace(id string) (*WorkspaceHandle, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if id == "" {
		id = e.activeWSID
	}
	ws, ok := e.workspaces[id]
	if !ok {
		return nil, fmt.Errorf("workspace %q not found", id)
	}
	return ws, nil
}

func (e *Engine) ListWorkspaces() ([]*agentdropv1.Workspace, string) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]*agentdropv1.Workspace, 0, len(e.workspaces))
	for _, ws := range e.workspaces {
		out = append(out, &agentdropv1.Workspace{
			Id:          ws.ID,
			Name:        ws.Name,
			OwnerId:     ws.OwnerID,
			CreatedAtMs: ws.CreatedAt,
			Plan:        ws.Plan,
		})
	}
	return out, e.activeWSID
}

func (e *Engine) CreateWorkspace(ctx context.Context, name, clientID string) (*agentdropv1.Workspace, error) {
	if name == "" {
		return nil, errors.New("workspace name is required")
	}
	id := db.NewID(protocol.PrefixWorkspace)
	wsDir := filepath.Join(e.dataDir, "workspaces", id)
	dbPath := filepath.Join(wsDir, "meta.db")
	now := time.Now().UnixMilli()

	ws, err := e.openWorkspaceHandle(id, name, e.userID, "free", dbPath, now)
	if err != nil {
		return nil, err
	}

	wk, err := newRandomKey32()
	if err != nil {
		_ = ws.DB.Close()
		return nil, err
	}
	wrappedWK, err := crypt.WrapKey(e.deviceKeys.BoxPublicKey, wk)
	if err != nil {
		_ = ws.DB.Close()
		return nil, err
	}
	ws.mu.Lock()
	ws.keys["ws"] = wk
	ws.mu.Unlock()

	if _, err := ws.DB.Exec(`INSERT INTO keys(scope, epoch, wrapped) VALUES ('ws', 1, ?)`, wrappedWK); err != nil {
		_ = ws.DB.Close()
		return nil, err
	}
	initials := computeInitials(e.userName)
	if _, err := ws.DB.Exec(
		`INSERT INTO members(user_id, name, email, initials, workspace_role, status, joined_at) VALUES (?, ?, ?, ?, 'owner', 'active', ?)`,
		e.userID, e.userName, e.userEmail, initials, now,
	); err != nil {
		_ = ws.DB.Close()
		return nil, err
	}
	if _, err := ws.DB.Exec(
		`INSERT INTO devices(device_id, user_id, agent_id, sign_pub, box_pub, name, platform, last_seen) VALUES (?, ?, NULL, ?, ?, ?, ?, ?)`,
		e.deviceID, e.userID, []byte(e.deviceKeys.SigningPublicKey), e.deviceKeys.BoxPublicKey[:], "This device", runtime.GOOS, now,
	); err != nil {
		_ = ws.DB.Close()
		return nil, err
	}

	_, err = e.daemonDB.Exec(
		`INSERT INTO workspaces(id, name, owner_id, db_path, plan, is_active, created_at) VALUES (?, ?, ?, ?, 'free', 1, ?)`,
		id, name, e.userID, dbPath, now,
	)
	if err != nil {
		_ = ws.DB.Close()
		return nil, err
	}
	_, _ = e.daemonDB.Exec(`UPDATE workspaces SET is_active = CASE WHEN id = ? THEN 1 ELSE 0 END`, id)

	e.mu.Lock()
	e.workspaces[id] = ws
	e.activeWSID = id
	e.mu.Unlock()

	return &agentdropv1.Workspace{
		Id:          id,
		Name:        name,
		OwnerId:     e.userID,
		CreatedAtMs: now,
		Plan:        "free",
	}, nil
}

func (e *Engine) SwitchWorkspace(id string) (*agentdropv1.Workspace, error) {
	ws, err := e.Workspace(id)
	if err != nil {
		return nil, err
	}
	if _, err := e.daemonDB.Exec(`UPDATE workspaces SET is_active = CASE WHEN id = ? THEN 1 ELSE 0 END`, id); err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.activeWSID = id
	e.mu.Unlock()
	return &agentdropv1.Workspace{
		Id:          ws.ID,
		Name:        ws.Name,
		OwnerId:     ws.OwnerID,
		CreatedAtMs: ws.CreatedAt,
		Plan:        ws.Plan,
	}, nil
}

func (e *Engine) folderKeyOrWorkspaceKey(ws *WorkspaceHandle, scope string) (crypt.Key, error) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if k, ok := ws.keys[scope]; ok {
		return k, nil
	}
	if k, ok := ws.keys["ws"]; ok {
		return k, nil
	}
	return crypt.Key{}, fmt.Errorf("no key available for scope %q", scope)
}

type opEnvelope struct {
	OpID         string `json:"op_id"`
	WorkspaceID  string `json:"ws"`
	Scope        string `json:"scope"`
	Entity       string `json:"entity"`
	EntityID     string `json:"entity_id"`
	OriginDevice string `json:"dev"`
	OriginSeq    uint64 `json:"seq"`
	HLC          uint64 `json:"hlc"`
	ActorID      string `json:"actor"`
	ActorType    string `json:"atype"`
	KeyEpoch     int    `json:"epoch"`
	Body         []byte `json:"body"`
	Sig          []byte `json:"sig"`
}

func (e *Engine) recordOp(tx *sql.Tx, ws *WorkspaceHandle, scope, entity, entityID, actorID, actorType string, payload any, hlc uint64) error {
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	k, err := e.folderKeyOrWorkspaceKey(ws, scope)
	if err != nil {
		return err
	}
	encBody, err := crypt.Encrypt(k, rawBody)
	if err != nil {
		return err
	}

	ws.mu.Lock()
	ws.originSeq++
	seq := ws.originSeq
	ws.mu.Unlock()

	opID := db.NewID(protocol.PrefixOp)
	env := opEnvelope{
		OpID:         opID,
		WorkspaceID:  ws.ID,
		Scope:        scope,
		Entity:       entity,
		EntityID:     entityID,
		OriginDevice: e.deviceID,
		OriginSeq:    seq,
		HLC:          hlc,
		ActorID:      actorID,
		ActorType:    actorType,
		KeyEpoch:     1,
		Body:         encBody,
	}
	signBytes, _ := json.Marshal(env)
	sig, err := crypt.Sign(e.deviceKeys.SigningPrivateKey, signBytes)
	if err != nil {
		return err
	}
	env.Sig = sig
	envBytes, _ := json.Marshal(env)

	_, err = tx.Exec(
		`INSERT INTO ops(origin_device, origin_seq, op_id, scope, entity, entity_id, hlc, envelope, relay_seq, applied) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)`,
		e.deviceID, seq, opID, scope, entity, entityID, int64(hlc), envBytes,
	)
	return err
}

func (ws *WorkspaceHandle) publishUpsert(entity, id, clientID string, data proto.Message) {
	ev := &agentdropv1.DaemonEvent{
		Payload: &agentdropv1.DaemonEvent_Upsert{
			Upsert: buildUpsert(entity, id, clientID, data),
		},
	}
	ws.Bus.Publish(ev, false)
}

func (ws *WorkspaceHandle) publishRemove(entity, id string) {
	ev := &agentdropv1.DaemonEvent{
		Payload: &agentdropv1.DaemonEvent_Remove{
			Remove: &agentdropv1.RemoveEvent{
				Entity: entity,
				Id:     id,
			},
		},
	}
	ws.Bus.Publish(ev, false)
}

func buildUpsert(entity, id, clientID string, msg proto.Message) *agentdropv1.UpsertEvent {
	u := &agentdropv1.UpsertEvent{
		Entity:   entity,
		Id:       id,
		ClientId: clientID,
	}
	switch v := msg.(type) {
	case *agentdropv1.SharedFolder:
		u.Data = &agentdropv1.UpsertEvent_Folder{Folder: v}
	case *agentdropv1.DriveFile:
		u.Data = &agentdropv1.UpsertEvent_File{File: v}
	case *agentdropv1.Transfer:
		u.Data = &agentdropv1.UpsertEvent_Transfer{Transfer: v}
	case *agentdropv1.Assignment:
		u.Data = &agentdropv1.UpsertEvent_Assignment{Assignment: v}
	case *agentdropv1.Branch:
		u.Data = &agentdropv1.UpsertEvent_Branch{Branch: v}
	case *agentdropv1.Agent:
		u.Data = &agentdropv1.UpsertEvent_Agent{Agent: v}
	case *agentdropv1.Member:
		u.Data = &agentdropv1.UpsertEvent_Member{Member: v}
	case *agentdropv1.DocMeta:
		u.Data = &agentdropv1.UpsertEvent_DocMeta{DocMeta: v}
	case *agentdropv1.Notification:
		u.Data = &agentdropv1.UpsertEvent_Notification{Notification: v}
	case *agentdropv1.AuditEvent:
		u.Data = &agentdropv1.UpsertEvent_Audit{Audit: v}
	case *agentdropv1.ActivityEvent:
		u.Data = &agentdropv1.UpsertEvent_Activity{Activity: v}
	case *agentdropv1.AppSettings:
		u.Data = &agentdropv1.UpsertEvent_Settings{Settings: v}
	}
	return u
}

func computeInitials(name string) string {
	if name == "" {
		return "AD"
	}
	parts := splitWords(name)
	if len(parts) == 1 {
		if len(parts[0]) >= 2 {
			return toUpper(parts[0][:2])
		}
		return toUpper(parts[0])
	}
	return toUpper(parts[0][:1] + parts[len(parts)-1][:1])
}

func splitWords(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '_' || r == '-' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func toUpper(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'a' && b[i] <= 'z' {
			b[i] -= 'a' - 'A'
		}
	}
	return string(b)
}
