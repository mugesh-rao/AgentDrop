// Package ydoc persists and serves Yjs documents in a workspace metadata DB.
package ydoc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/agentdrop/agentdrop/internal/ydoc/ygo/crdt"
)

const (
	compactUpdates = 500
	compactBytes   = 1 << 20
	markdownOrigin = "ydoc:markdown"
	editorField    = "default"
)

// ErrDocNotFound is returned for missing and deleted documents.
var ErrDocNotFound = errors.New("document not found")

// Manager coordinates document operations and connections for workspace DBs.
// Share one Manager across the daemon's WebSocket and Markdown entry points.
type Manager struct {
	mu    sync.Mutex
	rooms map[roomKey]*room
}

func NewManager() *Manager {
	return &Manager{rooms: make(map[roomKey]*room)}
}

type roomKey struct {
	db *sql.DB
	id string
}

type room struct {
	key  roomKey
	refs int // protected by Manager.mu

	mu                sync.Mutex
	doc               *crdt.Doc
	sequence          int64
	updates           int
	bytes             int64
	peers             map[*peer]struct{}
	presence          map[uint64]presence
	nextPresenceSweep time.Time
}

func (m *Manager) acquire(db *sql.DB, id string) (*room, func()) {
	key := roomKey{db, id}
	m.mu.Lock()
	if m.rooms == nil {
		m.rooms = make(map[roomKey]*room)
	}
	r := m.rooms[key]
	if r == nil {
		r = &room{key: key, peers: make(map[*peer]struct{}), presence: make(map[uint64]presence)}
		m.rooms[key] = r
	}
	r.refs++
	m.mu.Unlock()
	return r, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		r.refs--
		if r.refs == 0 {
			delete(m.rooms, key)
		}
	}
}

func checkDoc(ctx context.Context, db *sql.DB, id string) error {
	var exists int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM docs WHERE id = ? AND deleted_at IS NULL`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDocNotFound
	}
	return err
}

// load restores an active document from its newest full snapshot and the tail.
// The room must be locked.
func (r *room) load(ctx context.Context) error {
	if r.doc != nil {
		return nil
	}
	tx, err := r.key.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	doc := crdt.New()
	var sequence int64
	var snapshot []byte
	err = tx.QueryRowContext(ctx, `
		SELECT version, state_bin FROM doc_snapshots WHERE doc_id = ?
		ORDER BY version DESC LIMIT 1`, r.key.id).Scan(&sequence, &snapshot)
	switch {
	case err == nil:
		if err := crdt.ApplyUpdateV1(doc, snapshot, nil); err != nil {
			return fmt.Errorf("apply document snapshot: %w", err)
		}
	case !errors.Is(err, sql.ErrNoRows):
		return err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT origin_seq, update_bin FROM doc_updates WHERE doc_id = ? ORDER BY rowid`, r.key.id)
	if err != nil {
		return err
	}
	defer rows.Close()
	var count int
	var size int64
	for rows.Next() {
		var seq int64
		var update []byte
		if err := rows.Scan(&seq, &update); err != nil {
			return err
		}
		if err := crdt.ApplyUpdateV1(doc, update, nil); err != nil {
			return fmt.Errorf("replay document update %d: %w", seq, err)
		}
		sequence = max(sequence, seq)
		count++
		size += int64(len(update))
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.doc, r.sequence, r.updates, r.bytes = doc, sequence, count, size
	return nil
}

// persist commits the exact update bytes and any resulting compaction together.
// A failed write invalidates the in-memory state, so uncommitted edits cannot
// leak into subsequent sync responses. The room must be locked.
func (r *room) persist(ctx context.Context, device, actor string, update []byte, changed bool) (err error) {
	defer func() {
		if err != nil {
			r.doc = nil
		}
	}()
	tx, err := r.key.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UnixMilli()
	result, err := tx.ExecContext(ctx, `
		UPDATE docs SET updated_at = CASE WHEN ? THEN max(updated_at, ?) ELSE updated_at END
		WHERE id = ? AND deleted_at IS NULL`, changed, now, r.key.id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDocNotFound
	}
	seq := r.sequence + 1
	_, err = tx.ExecContext(ctx, `
		INSERT INTO doc_updates(doc_id, origin_device, origin_seq, actor_id, update_bin, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, r.key.id, device, seq, actor, update, now)
	if err != nil {
		return err
	}
	count, size := r.updates+1, r.bytes+int64(len(update))
	if count >= compactUpdates || size >= compactBytes {
		// The snapshot version is the highest sequence it covers. It doubles
		// as the durable watermark after deleting the compacted tail.
		_, err = tx.ExecContext(ctx, `
			INSERT INTO doc_snapshots(doc_id, version, state_bin, state_vector, created_at)
			VALUES (?, ?, ?, ?, ?)`, r.key.id, seq, crdt.EncodeStateAsUpdateV1(r.doc, nil),
			crdt.EncodeStateVectorV1(r.doc), now)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM doc_updates WHERE doc_id = ?`, r.key.id); err != nil {
			return err
		}
		count, size = 0, 0
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.sequence, r.updates, r.bytes = seq, count, size
	return nil
}
