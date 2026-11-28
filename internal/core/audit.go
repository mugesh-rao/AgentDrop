package core

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/storage/crypt"
	"github.com/agentdrop/agentdrop/pkg/protocol"
	"github.com/zeebo/blake3"
)

// GenerateSymmetricKey creates a random 32-byte key.
// Note: we also keep a helper here so core doesn't duplicate rand.Read boilerplate.
func init() {
	_ = crypt.Key{}
}

func newRandomKey32() (crypt.Key, error) {
	var k crypt.Key
	if _, err := rand.Read(k[:]); err != nil {
		return crypt.Key{}, err
	}
	return k, nil
}

func (e *Engine) appendAuditTx(tx *sql.Tx, ws *WorkspaceHandle, actorID, actorType, action, target, versionHash, detail string) (*agentdropv1.AuditEvent, error) {
	now := time.Now().UnixMilli()
	id := db.NewID(protocol.PrefixAudit)

	var prevHash []byte
	err := tx.QueryRow(`SELECT hash FROM audit_log ORDER BY rowid DESC LIMIT 1`).Scan(&prevHash)
	if err == sql.ErrNoRows {
		prevHash = make([]byte, 32)
	} else if err != nil {
		return nil, err
	}

	h := blake3.New()
	h.Write(prevHash)
	h.WriteString(id)
	h.WriteString(fmt.Sprintf("|%d|%s|%s|%s|%s|%s|%s", now, actorID, actorType, action, target, versionHash, detail))
	sum := h.Sum(nil)

	if _, err := tx.Exec(
		`INSERT INTO audit_log(id, at, actor_id, actor_type, action, target, version_hash, detail, prev_hash, hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, now, actorID, actorType, action, target, versionHash, detail, prevHash, sum,
	); err != nil {
		return nil, err
	}

	return &agentdropv1.AuditEvent{
		Id:          id,
		TimestampMs: now,
		ActorName:   e.resolveActorNameQ(tx, actorID),
		ActorType:   parseActorType(actorType),
		Action:      action,
		Path:        target,
		VersionHash: versionHash,
		Detail:      detail,
	}, nil
}

func (e *Engine) appendActivityTx(tx *sql.Tx, ws *WorkspaceHandle, actorID, actorType, verb, target string, sizeBytes int64) (*agentdropv1.ActivityEvent, error) {
	now := time.Now().UnixMilli()
	id := db.NewID(protocol.PrefixActivity)
	if _, err := tx.Exec(
		`INSERT INTO activity(id, at, actor_id, actor_type, verb, target, size_bytes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, now, actorID, actorType, verb, target, sizeBytes,
	); err != nil {
		return nil, err
	}
	return &agentdropv1.ActivityEvent{
		Id:          id,
		ActorName:   e.resolveActorNameQ(tx, actorID),
		ActorType:   parseActorType(actorType),
		Action:      verb,
		Target:      target,
		TimestampMs: now,
		SizeBytes:   sizeBytes,
	}, nil
}

func (e *Engine) appendNotificationTx(tx *sql.Tx, kind, title, body, link, tone string) (*agentdropv1.Notification, error) {
	now := time.Now().UnixMilli()
	id := db.NewID(protocol.PrefixNotify)
	if _, err := tx.Exec(
		`INSERT INTO notifications(id, kind, title, body, link, tone, created_at, read_at) VALUES (?, ?, ?, ?, ?, ?, ?, NULL)`,
		id, kind, title, body, link, tone, now,
	); err != nil {
		return nil, err
	}
	return &agentdropv1.Notification{
		Id:          id,
		Kind:        kind,
		Title:       title,
		Body:        body,
		Link:        link,
		Tone:        tone,
		CreatedAtMs: now,
		Unread:      true,
	}, nil
}

func (e *Engine) ListAudit(wsID, action, actorID string, limit int) ([]*agentdropv1.AuditEvent, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	query := `SELECT id, at, actor_id, actor_type, action, target, COALESCE(version_hash,''), COALESCE(detail,'') FROM audit_log WHERE 1=1`
	var args []any
	if action != "" {
		query += ` AND action = ?`
		args = append(args, action)
	}
	if actorID != "" {
		query += ` AND actor_id = ?`
		args = append(args, actorID)
	}
	query += ` ORDER BY at DESC, rowid DESC LIMIT ?`
	args = append(args, limit)

	rows, err := ws.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*agentdropv1.AuditEvent
	for rows.Next() {
		var id, aID, aType, act, target, vHash, detail string
		var at int64
		if err := rows.Scan(&id, &at, &aID, &aType, &act, &target, &vHash, &detail); err != nil {
			return nil, err
		}
		out = append(out, &agentdropv1.AuditEvent{
			Id:          id,
			TimestampMs: at,
			ActorName:   e.resolveActorName(ws, aID),
			ActorType:   parseActorType(aType),
			Action:      act,
			Path:        target,
			VersionHash: vHash,
			Detail:      detail,
		})
	}
	return out, rows.Err()
}

func (e *Engine) VerifyAudit(wsID string) (bool, int64, string, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return false, 0, "", err
	}
	rows, err := ws.DB.Query(`SELECT id, at, actor_id, actor_type, action, target, COALESCE(version_hash,''), COALESCE(detail,''), prev_hash, hash FROM audit_log ORDER BY rowid ASC`)
	if err != nil {
		return false, 0, "", err
	}
	defer rows.Close()

	expectedPrev := make([]byte, 32)
	var checked int64
	for rows.Next() {
		var id, aID, aType, act, target, vHash, detail string
		var at int64
		var prevHash, hash []byte
		if err := rows.Scan(&id, &at, &aID, &aType, &act, &target, &vHash, &detail, &prevHash, &hash); err != nil {
			return false, checked, "", err
		}
		if !bytes.Equal(prevHash, expectedPrev) {
			return false, checked, fmt.Sprintf("prev_hash mismatch at %s", id), nil
		}
		h := blake3.New()
		h.Write(prevHash)
		h.WriteString(id)
		h.WriteString(fmt.Sprintf("|%d|%s|%s|%s|%s|%s|%s", at, aID, aType, act, target, vHash, detail))
		sum := h.Sum(nil)
		if !bytes.Equal(sum, hash) {
			return false, checked, fmt.Sprintf("hash mismatch at %s", id), nil
		}
		expectedPrev = hash
		checked++
	}
	return true, checked, "", rows.Err()
}

func (e *Engine) ExportAudit(wsID, format string) ([]byte, string, error) {
	events, err := e.ListAudit(wsID, "", "", 500)
	if err != nil {
		return nil, "", err
	}
	if strings.EqualFold(format, "jsonl") {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		for _, ev := range events {
			if err := enc.Encode(ev); err != nil {
				return nil, "", err
			}
		}
		return buf.Bytes(), "agentdrop-audit.jsonl", nil
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"id", "timestamp_ms", "actor_name", "actor_type", "action", "path", "version_hash", "detail"})
	for _, ev := range events {
		_ = w.Write([]string{
			ev.Id,
			fmt.Sprintf("%d", ev.TimestampMs),
			ev.ActorName,
			ev.ActorType.String(),
			ev.Action,
			ev.Path,
			ev.VersionHash,
			ev.Detail,
		})
	}
	w.Flush()
	return buf.Bytes(), "agentdrop-audit.csv", nil
}

type rowQueryer interface {
	QueryRow(query string, args ...any) *sql.Row
}

func (e *Engine) resolveActorName(ws *WorkspaceHandle, actorID string) string {
	return e.resolveActorNameQ(ws.DB, actorID)
}

func (e *Engine) resolveActorNameQ(q rowQueryer, actorID string) string {
	if actorID == "" {
		return "System"
	}
	var name string
	if err := q.QueryRow(`SELECT name FROM members WHERE user_id = ?`, actorID).Scan(&name); err == nil && name != "" {
		return name
	}
	if err := q.QueryRow(`SELECT name FROM agents WHERE id = ?`, actorID).Scan(&name); err == nil && name != "" {
		return name
	}
	if actorID == e.userID && e.userName != "" {
		return e.userName
	}
	return actorID
}

func parseActorType(s string) agentdropv1.ActorType {
	if strings.EqualFold(s, "agent") {
		return agentdropv1.ActorType_ACTOR_TYPE_AGENT
	}
	return agentdropv1.ActorType_ACTOR_TYPE_HUMAN
}

func shortHashHex(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	h := hex.EncodeToString(b)
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
