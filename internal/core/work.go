package core

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/merge"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

// --- Snapshot & Stats ---

func (e *Engine) GetSnapshot(wsID string) (*agentdropv1.GetSnapshotResponse, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	cursor := ws.Bus.Cursor()

	var folders []*agentdropv1.SharedFolder
	if rows, err := ws.DB.Query(`SELECT id FROM folders WHERE deleted_at IS NULL ORDER BY name ASC`); err == nil {
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				if f, err := e.getFolder(ws, id); err == nil {
					folders = append(folders, f)
				}
			}
		}
		rows.Close()
	}

	files, _ := e.ListFiles(ws.ID, "")
	transfers, _ := e.ListTransfers(ws.ID)
	assignments, _ := e.ListAssignments(ws.ID, "", agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_UNSPECIFIED)
	branches, _ := e.ListBranches(ws.ID)
	agents, _ := e.ListAgents(ws.ID)
	members, _ := e.ListMembers(ws.ID)
	docs, _ := e.ListDocs(ws.ID, "")
	notifications, _ := e.ListNotifications(ws.ID)
	activity, _ := e.listActivity(ws, 50)
	settings, _ := e.GetSettings(ws.ID)

	return &agentdropv1.GetSnapshotResponse{
		Cursor: cursor,
		Workspace: &agentdropv1.Workspace{
			Id:          ws.ID,
			Name:        ws.Name,
			OwnerId:     ws.OwnerID,
			CreatedAtMs: ws.CreatedAt,
			Plan:        ws.Plan,
		},
		Folders:       folders,
		Files:         files,
		Transfers:     transfers,
		Assignments:   assignments,
		Branches:      branches,
		Agents:        agents,
		Members:       members,
		Docs:          docs,
		Notifications: notifications,
		Activity:      activity,
		Settings:      settings,
	}, nil
}

func (e *Engine) GetStats(wsID string) (*agentdropv1.GetStatsResponse, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	var localBytes int64
	_ = ws.DB.QueryRow(`SELECT COALESCE(SUM(size), 0) FROM chunks WHERE local = 1`).Scan(&localBytes)
	var totalFiles, totalVersions int32
	_ = ws.DB.QueryRow(`SELECT COUNT(*) FROM files WHERE deleted_at IS NULL`).Scan(&totalFiles)
	_ = ws.DB.QueryRow(`SELECT COUNT(*) FROM versions`).Scan(&totalVersions)

	return &agentdropv1.GetStatsResponse{
		LocalBytes:    localBytes,
		TotalFiles:    totalFiles,
		TotalVersions: totalVersions,
	}, nil
}

// --- Assignments ---

func (e *Engine) Assign(wsID, targetType, targetID, assigneeID string, assigneeType agentdropv1.ActorType, instructions string, status agentdropv1.AssignmentStatus, dueAtMs int64, clientID string) (*agentdropv1.Assignment, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	if status == agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_UNSPECIFIED {
		status = agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_IN_PROGRESS
	}
	id := db.NewID(protocol.PrefixAssignment)
	now := time.Now().UnixMilli()
	hlc := ws.HLC.Now()
	stStr := assignmentStatusToString(status)
	aTypeStr := actorTypeToString(assigneeType)

	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO assignments(id, target_type, target_id, assigned_by, assignee_id, assignee_type, status, instructions_enc, due_at, run_id, branch_id, created_at, updated_at, hlc)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, ?, ?, ?)`,
		id, targetType, targetID, e.userID, assigneeID, aTypeStr, stStr, []byte(instructions), nullInt64(dueAtMs), now, now, int64(hlc),
	); err != nil {
		return nil, err
	}
	if err := e.recordOp(tx, ws, "ws", "assignment", id, e.userID, "human", map[string]any{
		"target_type": targetType, "target_id": targetID, "assignee_id": assigneeID, "status": stStr,
	}, hlc); err != nil {
		return nil, err
	}
	auditEv, _ := e.appendAuditTx(tx, ws, e.userID, "human", "assign", targetID, "", fmt.Sprintf("Assigned to %s", assigneeID))
	notif, _ := e.appendNotificationTx(tx, "assignment", "New assignment", instructions, "/assignments", "info")
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	asg, err := e.getAssignment(ws, id)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("assignment", id, clientID, asg)
	if auditEv != nil {
		ws.publishUpsert("audit", auditEv.Id, "", auditEv)
	}
	if notif != nil {
		ws.publishUpsert("notification", notif.Id, "", notif)
	}
	return asg, nil
}

func (e *Engine) UpdateAssignmentStatus(wsID, assignmentID string, status agentdropv1.AssignmentStatus, note string) (*agentdropv1.Assignment, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	hlc := ws.HLC.Now()
	stStr := assignmentStatusToString(status)
	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE assignments SET status = ?, updated_at = ?, hlc = ? WHERE id = ?`, stStr, now, int64(hlc), assignmentID); err != nil {
		return nil, err
	}
	if err := e.recordOp(tx, ws, "ws", "assignment", assignmentID, e.userID, "human", map[string]any{"status": stStr, "note": note}, hlc); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	asg, err := e.getAssignment(ws, assignmentID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("assignment", assignmentID, "", asg)
	return asg, nil
}

func (e *Engine) RequestRedo(wsID, assignmentID, note string) (*agentdropv1.Assignment, error) {
	return e.UpdateAssignmentStatus(wsID, assignmentID, agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_REDO, note)
}

func (e *Engine) ListAssignments(wsID, assigneeID string, status agentdropv1.AssignmentStatus) ([]*agentdropv1.Assignment, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	q := `SELECT id FROM assignments WHERE 1=1`
	var args []any
	if assigneeID != "" {
		q += ` AND assignee_id = ?`
		args = append(args, assigneeID)
	}
	if status != agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_UNSPECIFIED {
		q += ` AND status = ?`
		args = append(args, assignmentStatusToString(status))
	}
	q += ` ORDER BY updated_at DESC`
	rows, err := ws.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Assignment
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			if a, err := e.getAssignment(ws, id); err == nil {
				out = append(out, a)
			}
		}
	}
	return out, rows.Err()
}

func (e *Engine) getAssignment(ws *WorkspaceHandle, id string) (*agentdropv1.Assignment, error) {
	var tType, tID, by, toID, toType, st string
	var instr []byte
	var dueAt, runID, branchID sql.NullString
	var updatedAt int64
	if err := ws.DB.QueryRow(
		`SELECT target_type, target_id, assigned_by, assignee_id, assignee_type, status, instructions_enc, due_at, run_id, branch_id, updated_at FROM assignments WHERE id = ?`, id,
	).Scan(&tType, &tID, &by, &toID, &toType, &st, &instr, &dueAt, &runID, &branchID, &updatedAt); err != nil {
		return nil, err
	}
	var fileName, folderID, folderPath, warning string
	var kind agentdropv1.FileKind
	if tType == "file" {
		var path string
		if ws.DB.QueryRow(`SELECT folder_id, path FROM files WHERE id = ?`, tID).Scan(&folderID, &path) == nil {
			fileName = filepath.Base(path)
			kind = DetectFileKind(path, nil)
			_ = ws.DB.QueryRow(`SELECT name FROM folders WHERE id = ?`, folderID).Scan(&folderPath)
		}
	}
	return &agentdropv1.Assignment{
		Id:                   id,
		TargetType:           tType,
		TargetId:             tID,
		FileName:             fileName,
		FolderId:             folderID,
		FolderPath:           folderPath,
		Kind:                 kind,
		AssignedBy:           e.resolveActorName(ws, by),
		AssignedToId:         toID,
		Status:               stringToAssignmentStatus(st),
		Instructions:         string(instr),
		SourceChangedWarning: warning,
		UpdatedAtMs:          updatedAt,
		RunId:                runID.String,
		BranchId:             branchID.String,
	}, nil
}

// --- Branches ---

func (e *Engine) CreateBranch(wsID, name, agentID, assignmentID, task, folderID string) (*agentdropv1.Branch, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	id := db.NewID(protocol.PrefixBranch)
	now := time.Now().UnixMilli()
	hlc := ws.HLC.Now()

	// Snapshot current folder head versions as base_snapshot.
	snap := map[string]string{}
	rows, err := ws.DB.Query(`SELECT path, COALESCE(head_version,'') FROM files WHERE folder_id = ? AND deleted_at IS NULL`, folderID)
	if err == nil {
		for rows.Next() {
			var p, hv string
			if rows.Scan(&p, &hv) == nil && hv != "" {
				snap[p] = hv
			}
		}
		rows.Close()
	}
	snapJSON, _ := json.Marshal(snap)

	if _, err := ws.DB.Exec(
		`INSERT INTO branches(id, name, agent_id, assignment_id, task, folder_id, base_snapshot, status, written_bytes, created_at, hlc)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'running', 0, ?, ?)`,
		id, name, nullIfEmpty(agentID), nullIfEmpty(assignmentID), task, folderID, string(snapJSON), now, int64(hlc),
	); err != nil {
		return nil, err
	}
	br, err := e.getBranch(ws, id)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("branch", id, "", br)
	return br, nil
}

func (e *Engine) AddBranchEntry(wsID, branchID, relPath, versionID, baseVersionID string, writtenBytes int64) error {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return err
	}
	if _, err := ws.DB.Exec(
		`INSERT INTO branch_entries(branch_id, path, version_id, base_version_id) VALUES (?, ?, ?, ?)
		 ON CONFLICT(branch_id, path) DO UPDATE SET version_id=excluded.version_id`,
		branchID, relPath, nullIfEmpty(versionID), nullIfEmpty(baseVersionID),
	); err != nil {
		return err
	}
	_, _ = ws.DB.Exec(`UPDATE branches SET written_bytes = written_bytes + ? WHERE id = ?`, writtenBytes, branchID)
	if br, err := e.getBranch(ws, branchID); err == nil {
		ws.publishUpsert("branch", branchID, "", br)
	}
	return nil
}

func (e *Engine) SubmitBranch(wsID, branchID string) (*agentdropv1.Branch, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE branches SET status = 'ready', hlc = ? WHERE id = ?`, int64(hlc), branchID); err != nil {
		return nil, err
	}
	br, err := e.getBranch(ws, branchID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("branch", branchID, "", br)
	return br, nil
}

func (e *Engine) ListBranches(wsID string) ([]*agentdropv1.Branch, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT id FROM branches ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Branch
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			if br, err := e.getBranch(ws, id); err == nil {
				out = append(out, br)
			}
		}
	}
	return out, rows.Err()
}

func (e *Engine) GetBranchDiff(wsID, branchID, targetPath string) (string, []*agentdropv1.DiffLine, string, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return "", nil, "", err
	}
	var folderID string
	if err := ws.DB.QueryRow(`SELECT folder_id FROM branches WHERE id = ?`, branchID).Scan(&folderID); err != nil {
		return "", nil, "", err
	}
	var verID, baseVerID sql.NullString
	if targetPath == "" {
		_ = ws.DB.QueryRow(`SELECT path, version_id, base_version_id FROM branch_entries WHERE branch_id = ? LIMIT 1`, branchID).
			Scan(&targetPath, &verID, &baseVerID)
	} else {
		_ = ws.DB.QueryRow(`SELECT version_id, base_version_id FROM branch_entries WHERE branch_id = ? AND path = ?`, branchID, targetPath).
			Scan(&verID, &baseVerID)
	}
	if targetPath == "" {
		return "", nil, "", nil
	}
	var baseText, branchText string
	if baseVerID.Valid && baseVerID.String != "" {
		if b, err := e.ReadVersionBytes(ws, baseVerID.String); err == nil {
			baseText = string(b)
		}
	}
	if verID.Valid && verID.String != "" {
		if b, err := e.ReadVersionBytes(ws, verID.String); err == nil {
			branchText = string(b)
		}
	}
	diff := merge.ComputeDiff(baseText, branchText)
	lines := make([]*agentdropv1.DiffLine, 0, len(diff))
	for _, d := range diff {
		lines = append(lines, &agentdropv1.DiffLine{Type: string(d.Type), Text: d.Text})
	}
	return targetPath, lines, "", nil
}

func (e *Engine) MergeBranch(wsID, branchID string) (*agentdropv1.Branch, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	var folderID string
	if err := ws.DB.QueryRow(`SELECT folder_id FROM branches WHERE id = ?`, branchID).Scan(&folderID); err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT path, version_id, base_version_id FROM branch_entries WHERE branch_id = ?`, branchID)
	if err != nil {
		return nil, err
	}
	type entry struct {
		path, ver, baseVer string
	}
	var entries []entry
	for rows.Next() {
		var p string
		var v, bv sql.NullString
		if rows.Scan(&p, &v, &bv) == nil {
			entries = append(entries, entry{path: p, ver: v.String, baseVer: bv.String})
		}
	}
	rows.Close()

	for _, ent := range entries {
		var mainHead sql.NullString
		_ = ws.DB.QueryRow(`SELECT head_version FROM files WHERE folder_id = ? AND path = ? AND deleted_at IS NULL`, folderID, ent.path).Scan(&mainHead)

		branchBytes, err := e.ReadVersionBytes(ws, ent.ver)
		if err != nil {
			return nil, err
		}
		if mainHead.Valid && mainHead.String != "" && mainHead.String != ent.baseVer {
			// Concurrent change on main: run 3-way merge!
			var baseText string
			if ent.baseVer != "" {
				if bb, err := e.ReadVersionBytes(ws, ent.baseVer); err == nil {
					baseText = string(bb)
				}
			}
			mainBytes, err := e.ReadVersionBytes(ws, mainHead.String)
			if err != nil {
				return nil, err
			}
			ext := strings.ToLower(filepath.Ext(ent.path))
			var merged string
			var conflict bool
			if ext == ".csv" || ext == ".tsv" || ext == ".jsonl" {
				merged, conflict = merge.MergeTabular(strings.TrimPrefix(ext, "."), baseText, string(mainBytes), string(branchBytes), "")
			} else if isTextLike(ent.path, branchBytes) {
				merged, conflict = merge.ThreeWayText(baseText, string(mainBytes), string(branchBytes))
			} else {
				conflict = true
			}
			if conflict {
				_, _ = ws.DB.Exec(`UPDATE branches SET status = 'conflict' WHERE id = ?`, branchID)
				br, _ := e.getBranch(ws, branchID)
				ws.publishUpsert("branch", branchID, "", br)
				return br, nil
			}
			branchBytes = []byte(merged)
		}
		_, err = e.CommitFileBytes(nil, wsID, folderID, ent.path, branchBytes, e.userID, "human", "Merged branch "+branchID, "", "", nil)
		if err != nil {
			return nil, err
		}
	}

	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE branches SET status = 'merged', hlc = ? WHERE id = ?`, int64(hlc), branchID); err != nil {
		return nil, err
	}
	br, err := e.getBranch(ws, branchID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("branch", branchID, "", br)
	return br, nil
}

func (e *Engine) DiscardBranch(wsID, branchID string) (*agentdropv1.Branch, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE branches SET status = 'discarded', hlc = ? WHERE id = ?`, int64(hlc), branchID); err != nil {
		return nil, err
	}
	br, err := e.getBranch(ws, branchID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("branch", branchID, "", br)
	return br, nil
}

func (e *Engine) RebaseBranch(wsID, branchID string) (*agentdropv1.Branch, error) {
	return e.MergeBranch(wsID, branchID)
}

func (e *Engine) ResolveConflict(wsID, branchID, path, choice, customText string) (*agentdropv1.Branch, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	var folderID string
	if err := ws.DB.QueryRow(`SELECT folder_id FROM branches WHERE id = ?`, branchID).Scan(&folderID); err != nil {
		return nil, err
	}
	if choice == "custom" {
		_, err = e.CommitFileBytes(nil, wsID, folderID, path, []byte(customText), e.userID, "human", "Resolved conflict manually", "", "", nil)
		if err != nil {
			return nil, err
		}
	} else if choice == "theirs" {
		var verID string
		if err := ws.DB.QueryRow(`SELECT version_id FROM branch_entries WHERE branch_id = ? AND path = ?`, branchID, path).Scan(&verID); err == nil {
			if b, rerr := e.ReadVersionBytes(ws, verID); rerr == nil {
				_, _ = e.CommitFileBytes(nil, wsID, folderID, path, b, e.userID, "human", "Resolved conflict (branch)", "", "", nil)
			}
		}
	}
	_, _ = ws.DB.Exec(`UPDATE branches SET status = 'merged' WHERE id = ?`, branchID)
	br, err := e.getBranch(ws, branchID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("branch", branchID, "", br)
	return br, nil
}

func (e *Engine) getBranch(ws *WorkspaceHandle, id string) (*agentdropv1.Branch, error) {
	var name, task, folderID, status string
	var agentID sql.NullString
	var writtenBytes, createdAt int64
	if err := ws.DB.QueryRow(
		`SELECT name, agent_id, COALESCE(task,''), folder_id, status, written_bytes, created_at FROM branches WHERE id = ?`, id,
	).Scan(&name, &agentID, &task, &folderID, &status, &writtenBytes, &createdAt); err != nil {
		return nil, err
	}
	var baseFolder string
	_ = ws.DB.QueryRow(`SELECT name FROM folders WHERE id = ?`, folderID).Scan(&baseFolder)

	var changes []*agentdropv1.BranchChange
	rows, err := ws.DB.Query(`SELECT path, COALESCE(base_version_id,'') FROM branch_entries WHERE branch_id = ?`, id)
	if err == nil {
		for rows.Next() {
			var p, bv string
			if rows.Scan(&p, &bv) == nil {
				ch := "modified"
				if bv == "" {
					ch = "added"
				}
				changes = append(changes, &agentdropv1.BranchChange{Path: p, Change: ch})
			}
		}
		rows.Close()
	}
	previewPath, previewLines, _, _ := e.GetBranchDiff(ws.ID, id, "")
	return &agentdropv1.Branch{
		Id:           id,
		Name:         name,
		AgentId:      agentID.String,
		Task:         task,
		Status:       stringToBranchStatus(status),
		CreatedAtMs:  createdAt,
		FolderId:     folderID,
		BaseFolder:   baseFolder,
		Changes:      changes,
		PreviewPath:  previewPath,
		PreviewLines: previewLines,
		WrittenMb:    float64(writtenBytes) / (1024 * 1024),
	}, nil
}

// --- Agents & Tokens ---

func (e *Engine) ConnectAgent(wsID, name, tool, connection string, scopes []*agentdropv1.AgentScope, ttl, clientID string) (*agentdropv1.Agent, string, string, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, "", "", err
	}
	id := db.NewID(protocol.PrefixAgent)
	handle := "@" + strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "-"))
	hlc := ws.HLC.Now()
	now := time.Now().UnixMilli()

	tokenPlain, tokenHash := generatePrefixedToken(protocol.AgentTokenPrefix)
	scopesJSON, _ := json.Marshal(scopes)
	expiresAt := ttlToExpiryMs(ttl, now)

	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, "", "", err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO agents(id, name, handle, tool, connection, created_by, disconnected_at, hlc) VALUES (?, ?, ?, ?, ?, ?, NULL, ?)`,
		id, name, handle, tool, connection, e.userID, int64(hlc),
	); err != nil {
		return nil, "", "", err
	}
	if _, err := tx.Exec(
		`INSERT INTO agent_tokens(token_hash, agent_id, scopes, expires_at, revoked_at, last_used) VALUES (?, ?, ?, ?, NULL, ?)`,
		tokenHash, id, string(scopesJSON), nullInt64(expiresAt), now,
	); err != nil {
		return nil, "", "", err
	}
	auditEv, _ := e.appendAuditTx(tx, ws, e.userID, "human", "token", name, "", fmt.Sprintf("Issued %s token (%s)", tool, ttl))
	if err := tx.Commit(); err != nil {
		return nil, "", "", err
	}

	ag, err := e.getAgent(ws, id)
	if err != nil {
		return nil, "", "", err
	}
	ws.publishUpsert("agent", id, clientID, ag)
	if auditEv != nil {
		ws.publishUpsert("audit", auditEv.Id, "", auditEv)
	}
	snippet := buildMCPSnippet(tool, e.getDeviceSetting("mcp_endpoint", protocol.DefaultMCPEndpoint), tokenPlain)
	return ag, tokenPlain, snippet, nil
}

func (e *Engine) ValidateAgentToken(wsID, rawToken string) (string, []*agentdropv1.AgentScope, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256([]byte(rawToken))
	var agentID, scopesJSON string
	var expiresAt, revokedAt sql.NullInt64
	if err := ws.DB.QueryRow(
		`SELECT agent_id, scopes, expires_at, revoked_at FROM agent_tokens WHERE token_hash = ?`, sum[:],
	).Scan(&agentID, &scopesJSON, &expiresAt, &revokedAt); err != nil {
		return "", nil, errors.New("invalid agent token")
	}
	if revokedAt.Valid {
		return "", nil, errors.New("agent token has been revoked")
	}
	now := time.Now().UnixMilli()
	if expiresAt.Valid && expiresAt.Int64 > 0 && now > expiresAt.Int64 {
		return "", nil, errors.New("agent token has expired")
	}
	if e.breaker.IsTripped(agentID) {
		return "", nil, errors.New("agent token paused by circuit breaker")
	}
	_, _ = ws.DB.Exec(`UPDATE agent_tokens SET last_used = ? WHERE token_hash = ?`, now, sum[:])
	var scopes []*agentdropv1.AgentScope
	_ = json.Unmarshal([]byte(scopesJSON), &scopes)
	return agentID, scopes, nil
}

func (e *Engine) ListAgents(wsID string) ([]*agentdropv1.Agent, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT id FROM agents WHERE disconnected_at IS NULL ORDER BY hlc DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Agent
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			if ag, err := e.getAgent(ws, id); err == nil {
				out = append(out, ag)
			}
		}
	}
	return out, rows.Err()
}

func (e *Engine) RotateAgentToken(wsID, agentID, ttl string) (string, string, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return "", "", err
	}
	var tool, scopesJSON string
	_ = ws.DB.QueryRow(`SELECT tool FROM agents WHERE id = ?`, agentID).Scan(&tool)
	_ = ws.DB.QueryRow(`SELECT scopes FROM agent_tokens WHERE agent_id = ? AND revoked_at IS NULL LIMIT 1`, agentID).Scan(&scopesJSON)
	now := time.Now().UnixMilli()
	_, _ = ws.DB.Exec(`UPDATE agent_tokens SET revoked_at = ? WHERE agent_id = ? AND revoked_at IS NULL`, now, agentID)
	tokenPlain, tokenHash := generatePrefixedToken(protocol.AgentTokenPrefix)
	_, err = ws.DB.Exec(
		`INSERT INTO agent_tokens(token_hash, agent_id, scopes, expires_at, revoked_at, last_used) VALUES (?, ?, ?, ?, NULL, ?)`,
		tokenHash, agentID, scopesJSON, nullInt64(ttlToExpiryMs(ttl, now)), now,
	)
	if err != nil {
		return "", "", err
	}
	e.breaker.Reset(agentID)
	return tokenPlain, buildMCPSnippet(tool, e.getDeviceSetting("mcp_endpoint", protocol.DefaultMCPEndpoint), tokenPlain), nil
}

func (e *Engine) DisconnectAgent(wsID, agentID string) error {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	_, _ = ws.DB.Exec(`UPDATE agents SET disconnected_at = ? WHERE id = ?`, now, agentID)
	_, _ = ws.DB.Exec(`UPDATE agent_tokens SET revoked_at = ? WHERE agent_id = ?`, now, agentID)
	ws.publishRemove("agent", agentID)
	return nil
}

func (e *Engine) getAgent(ws *WorkspaceHandle, id string) (*agentdropv1.Agent, error) {
	var name, handle, tool, conn string
	if err := ws.DB.QueryRow(`SELECT name, handle, tool, connection FROM agents WHERE id = ?`, id).
		Scan(&name, &handle, &tool, &conn); err != nil {
		return nil, err
	}
	var scopesJSON string
	var lastUsed sql.NullInt64
	_ = ws.DB.QueryRow(`SELECT scopes, last_used FROM agent_tokens WHERE agent_id = ? AND revoked_at IS NULL ORDER BY last_used DESC LIMIT 1`, id).
		Scan(&scopesJSON, &lastUsed)
	var scopes []*agentdropv1.AgentScope
	_ = json.Unmarshal([]byte(scopesJSON), &scopes)

	return &agentdropv1.Agent{
		Id:           id,
		Name:         name,
		Handle:       handle,
		Tool:         tool,
		Connection:   conn,
		Protocol:     "MCP",
		Status:       "Idle",
		LastSeenMs:   lastUsed.Int64,
		FolderAccess: scopes,
	}, nil
}

// --- Settings, Notifications, Members, Transfers, Docs stubs ---

func (e *Engine) GetSettings(wsID string) (*agentdropv1.AppSettings, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	home, _ := os.UserHomeDir()
	defaultMount := filepath.Join(home, "AgentDrop")
	return &agentdropv1.AppSettings{
		LaunchAtLogin:      e.getDeviceSettingBool("launch_at_login", false),
		ShowTrayHud:        e.getDeviceSettingBool("show_tray_hud", true),
		MountPath:          e.getDeviceSetting("mount_path", defaultMount),
		AutoMount:          e.getDeviceSettingBool("auto_mount", true),
		LanFirst:           e.getDeviceSettingBool("lan_first", true),
		PredictivePrefetch: e.getDeviceSettingBool("predictive_prefetch", false),
		HideSuperseded:     e.getDeviceSettingBool("hide_superseded", false),
		NotifyTransfers:    e.getDeviceSettingBool("notify_transfers", true),
		NotifyAssignments:  e.getDeviceSettingBool("notify_assignments", true),
		NotifyStale:        e.getDeviceSettingBool("notify_stale", true),
		McpEndpoint:        e.getDeviceSetting("mcp_endpoint", protocol.DefaultMCPEndpoint),
		RelayUrl:           e.getDeviceSetting("relay_url", protocol.DefaultRelayURL),
		StorageTier:        stringToStorageTier(e.getWorkspacePolicy(ws, "storage_tier", "local")),
		Bucket:             e.getWorkspacePolicy(ws, "bucket", ""),
		SecretScanner:      e.getWorkspacePolicyBool(ws, "secret_scanner", true),
		CircuitBreaker:     e.getWorkspacePolicyBool(ws, "circuit_breaker", true),
		PlanfenceAlerts:    e.getWorkspacePolicyBool(ws, "planfence_alerts", true),
		RequireApproval:    e.getWorkspacePolicyBool(ws, "require_approval", true),
		TokenTtl:           e.getWorkspacePolicy(ws, "token_ttl", "8h"),
	}, nil
}

func (e *Engine) UpdateDeviceSettings(req *agentdropv1.UpdateDeviceSettingsRequest) (*agentdropv1.AppSettings, error) {
	if req.LaunchAtLogin != nil {
		_ = e.setDeviceSettingBool("launch_at_login", *req.LaunchAtLogin)
	}
	if req.ShowTrayHud != nil {
		_ = e.setDeviceSettingBool("show_tray_hud", *req.ShowTrayHud)
	}
	if req.MountPath != nil {
		_ = e.setDeviceSetting("mount_path", *req.MountPath)
	}
	if req.AutoMount != nil {
		_ = e.setDeviceSettingBool("auto_mount", *req.AutoMount)
	}
	if req.LanFirst != nil {
		_ = e.setDeviceSettingBool("lan_first", *req.LanFirst)
	}
	if req.PredictivePrefetch != nil {
		_ = e.setDeviceSettingBool("predictive_prefetch", *req.PredictivePrefetch)
	}
	if req.HideSuperseded != nil {
		_ = e.setDeviceSettingBool("hide_superseded", *req.HideSuperseded)
	}
	if req.NotifyTransfers != nil {
		_ = e.setDeviceSettingBool("notify_transfers", *req.NotifyTransfers)
	}
	if req.NotifyAssignments != nil {
		_ = e.setDeviceSettingBool("notify_assignments", *req.NotifyAssignments)
	}
	if req.NotifyStale != nil {
		_ = e.setDeviceSettingBool("notify_stale", *req.NotifyStale)
	}
	if req.RelayUrl != nil {
		_ = e.setDeviceSetting("relay_url", *req.RelayUrl)
	}
	s, err := e.GetSettings("")
	if err == nil {
		if ws, werr := e.Workspace(""); werr == nil {
			ws.publishUpsert("settings", "settings", "", s)
		}
	}
	return s, err
}

func (e *Engine) UpdateWorkspacePolicy(req *agentdropv1.UpdateWorkspacePolicyRequest) (*agentdropv1.AppSettings, error) {
	ws, err := e.Workspace(req.WorkspaceId)
	if err != nil {
		return nil, err
	}
	if req.SecretScanner != nil {
		_ = e.setWorkspacePolicy(ws, "secret_scanner", fmt.Sprintf("%t", *req.SecretScanner))
	}
	if req.CircuitBreaker != nil {
		_ = e.setWorkspacePolicy(ws, "circuit_breaker", fmt.Sprintf("%t", *req.CircuitBreaker))
	}
	if req.PlanfenceAlerts != nil {
		_ = e.setWorkspacePolicy(ws, "planfence_alerts", fmt.Sprintf("%t", *req.PlanfenceAlerts))
	}
	if req.RequireApproval != nil {
		_ = e.setWorkspacePolicy(ws, "require_approval", fmt.Sprintf("%t", *req.RequireApproval))
	}
	if req.TokenTtl != nil {
		_ = e.setWorkspacePolicy(ws, "token_ttl", *req.TokenTtl)
	}
	s, err := e.GetSettings(ws.ID)
	if err == nil {
		ws.publishUpsert("settings", "settings", "", s)
	}
	return s, err
}

func (e *Engine) ListMembers(wsID string) ([]*agentdropv1.Member, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT user_id, name, COALESCE(email,''), COALESCE(initials,''), workspace_role, status, COALESCE(joined_at,0) FROM members ORDER BY joined_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Member
	for rows.Next() {
		var id, name, email, initStr, role, status string
		var joined int64
		if rows.Scan(&id, &name, &email, &initStr, &role, &status, &joined) == nil {
			out = append(out, &agentdropv1.Member{
				UserId:        id,
				Name:          name,
				Email:         email,
				Initials:      initStr,
				WorkspaceRole: role,
				Status:        status,
				Online:        id == e.userID,
				JoinedAtMs:    joined,
			})
		}
	}
	return out, rows.Err()
}

func (e *Engine) ListDevices(wsID string) ([]*agentdropv1.Device, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT device_id, COALESCE(user_id,''), COALESCE(agent_id,''), COALESCE(name,''), COALESCE(platform,''), COALESCE(revoked_at,0), COALESCE(last_seen,0) FROM devices`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Device
	for rows.Next() {
		var id, uID, aID, name, plat string
		var rev, seen int64
		if rows.Scan(&id, &uID, &aID, &name, &plat, &rev, &seen) == nil {
			out = append(out, &agentdropv1.Device{
				DeviceId:    id,
				UserId:      uID,
				AgentId:     aID,
				Name:        name,
				Platform:    plat,
				RevokedAtMs: rev,
				LastSeenMs:  seen,
				IsCurrent:   id == e.deviceID,
			})
		}
	}
	return out, rows.Err()
}

func (e *Engine) ListTransfers(wsID string) ([]*agentdropv1.Transfer, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT id, version_id, direction, bytes_total, bytes_done, paused, state, created_at, COALESCE(finished_at,0) FROM transfers ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Transfer
	for rows.Next() {
		var id, verID, dir, state string
		var total, done, created, finished int64
		var paused int
		if rows.Scan(&id, &verID, &dir, &total, &done, &paused, &state, &created, &finished) == nil {
			var progress float64
			if total > 0 {
				progress = float64(done) / float64(total) * 100
			}
			td := agentdropv1.TransferDirection_TRANSFER_DIRECTION_INCOMING
			if dir == "outgoing" {
				td = agentdropv1.TransferDirection_TRANSFER_DIRECTION_OUTGOING
			}
			out = append(out, &agentdropv1.Transfer{
				Id:            id,
				VersionId:     verID,
				Direction:     td,
				Progress:      progress,
				BytesTotal:    total,
				BytesDone:     done,
				Paused:        paused == 1,
				State:         state,
				CompletedAtMs: finished,
			})
		}
	}
	return out, rows.Err()
}

func (e *Engine) ListDocs(wsID, folderID string) ([]*agentdropv1.DocMeta, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	q := `SELECT id, folder_id, title, md_path, created_by, updated_at, COALESCE(deleted_at,0) FROM docs WHERE deleted_at IS NULL`
	var args []any
	if folderID != "" {
		q += ` AND folder_id = ?`
		args = append(args, folderID)
	}
	q += ` ORDER BY updated_at DESC`
	rows, err := ws.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.DocMeta
	for rows.Next() {
		var id, fid, title, mdPath, createdBy string
		var updatedAt, deletedAt int64
		if rows.Scan(&id, &fid, &title, &mdPath, &createdBy, &updatedAt, &deletedAt) == nil {
			out = append(out, &agentdropv1.DocMeta{
				Id:          id,
				FolderId:    fid,
				Title:       title,
				MdPath:      mdPath,
				CreatedBy:   createdBy,
				UpdatedAtMs: updatedAt,
				DeletedAtMs: deletedAt,
			})
		}
	}
	return out, rows.Err()
}

func (e *Engine) ListNotifications(wsID string) ([]*agentdropv1.Notification, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT id, kind, title, COALESCE(body,''), COALESCE(link,''), tone, created_at, read_at FROM notifications ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.Notification
	for rows.Next() {
		var id, kind, title, body, link, tone string
		var createdAt int64
		var readAt sql.NullInt64
		if rows.Scan(&id, &kind, &title, &body, &link, &tone, &createdAt, &readAt) == nil {
			out = append(out, &agentdropv1.Notification{
				Id:          id,
				Kind:        kind,
				Title:       title,
				Body:        body,
				Link:        link,
				Tone:        tone,
				CreatedAtMs: createdAt,
				Unread:      !readAt.Valid,
			})
		}
	}
	return out, rows.Err()
}

func (e *Engine) MarkNotificationRead(wsID, id string) error {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return err
	}
	_, err = ws.DB.Exec(`UPDATE notifications SET read_at = ? WHERE id = ?`, time.Now().UnixMilli(), id)
	return err
}

func (e *Engine) MarkAllNotificationsRead(wsID string) error {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return err
	}
	_, err = ws.DB.Exec(`UPDATE notifications SET read_at = ? WHERE read_at IS NULL`, time.Now().UnixMilli())
	return err
}

func (e *Engine) listActivity(ws *WorkspaceHandle, limit int) ([]*agentdropv1.ActivityEvent, error) {
	rows, err := ws.DB.Query(`SELECT id, at, COALESCE(actor_id,''), COALESCE(actor_type,'human'), verb, target, COALESCE(size_bytes,0) FROM activity ORDER BY at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.ActivityEvent
	for rows.Next() {
		var id, aID, aType, verb, target string
		var at, size int64
		if rows.Scan(&id, &at, &aID, &aType, &verb, &target, &size) == nil {
			out = append(out, &agentdropv1.ActivityEvent{
				Id:          id,
				ActorName:   e.resolveActorName(ws, aID),
				ActorType:   parseActorType(aType),
				Action:      verb,
				Target:      target,
				TimestampMs: at,
				SizeBytes:   size,
			})
		}
	}
	return out, rows.Err()
}

// --- Helpers ---

func (e *Engine) getDeviceSetting(k, def string) string {
	var v string
	if err := e.daemonDB.QueryRow(`SELECT v FROM device_settings WHERE k = ?`, k).Scan(&v); err != nil {
		return def
	}
	return v
}

func (e *Engine) setDeviceSetting(k, v string) error {
	_, err := e.daemonDB.Exec(
		`INSERT INTO device_settings(k, v, updated_at) VALUES (?, ?, ?) ON CONFLICT(k) DO UPDATE SET v=excluded.v, updated_at=excluded.updated_at`,
		k, v, time.Now().UnixMilli(),
	)
	return err
}

func (e *Engine) getDeviceSettingBool(k string, def bool) bool {
	v := e.getDeviceSetting(k, "")
	if v == "" {
		return def
	}
	return v == "true" || v == "1"
}

func (e *Engine) setDeviceSettingBool(k string, v bool) error {
	return e.setDeviceSetting(k, fmt.Sprintf("%t", v))
}

func (e *Engine) getWorkspacePolicy(ws *WorkspaceHandle, k, def string) string {
	var v string
	if err := ws.DB.QueryRow(`SELECT v FROM policy WHERE k = ?`, k).Scan(&v); err != nil {
		return def
	}
	return v
}

func (e *Engine) setWorkspacePolicy(ws *WorkspaceHandle, k, v string) error {
	_, err := ws.DB.Exec(
		`INSERT INTO policy(k, v, hlc) VALUES (?, ?, ?) ON CONFLICT(k) DO UPDATE SET v=excluded.v, hlc=excluded.hlc`,
		k, v, int64(ws.HLC.Now()),
	)
	return err
}

func (e *Engine) getWorkspacePolicyBool(ws *WorkspaceHandle, k string, def bool) bool {
	v := e.getWorkspacePolicy(ws, k, "")
	if v == "" {
		return def
	}
	return v == "true" || v == "1"
}

func generatePrefixedToken(prefix string) (plain string, hash []byte) {
	var buf [16]byte
	_, _ = rand.Read(buf[:])
	enc := strings.ToLower(strings.TrimRight(base32.StdEncoding.EncodeToString(buf[:]), "="))
	plain = prefix + enc
	sum := sha256.Sum256([]byte(plain))
	return plain, sum[:]
}

func ttlToExpiryMs(ttl string, nowMs int64) int64 {
	switch ttl {
	case "5m":
		return nowMs + int64(5*time.Minute/time.Millisecond)
	case "1h":
		return nowMs + int64(time.Hour/time.Millisecond)
	case "8h":
		return nowMs + int64(8*time.Hour/time.Millisecond)
	case "24h":
		return nowMs + int64(24*time.Hour/time.Millisecond)
	default:
		return 0
	}
}

func buildMCPSnippet(tool, endpoint, token string) string {
	switch tool {
	case "Claude Code":
		return fmt.Sprintf("claude mcp add --transport http agentdrop %s --header \"Authorization: Bearer %s\"", endpoint, token)
	default:
		cfg := map[string]any{
			"mcpServers": map[string]any{
				"agentdrop": map[string]any{
					"url": endpoint,
					"headers": map[string]string{
						"Authorization": "Bearer " + token,
					},
				},
			},
		}
		b, _ := json.MarshalIndent(cfg, "", "  ")
		return string(b)
	}
}

func assignmentStatusToString(s agentdropv1.AssignmentStatus) string {
	switch s {
	case agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_IN_PROGRESS:
		return "in_progress"
	case agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_NEEDS_REVIEW:
		return "needs_review"
	case agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_APPROVED:
		return "approved"
	case agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_REDO:
		return "redo"
	default:
		return "in_progress"
	}
}

func stringToAssignmentStatus(s string) agentdropv1.AssignmentStatus {
	switch s {
	case "in_progress":
		return agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_IN_PROGRESS
	case "needs_review":
		return agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_NEEDS_REVIEW
	case "approved":
		return agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_APPROVED
	case "redo":
		return agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_REDO
	default:
		return agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_IN_PROGRESS
	}
}

func stringToBranchStatus(s string) agentdropv1.BranchStatus {
	switch s {
	case "running":
		return agentdropv1.BranchStatus_BRANCH_STATUS_RUNNING
	case "ready":
		return agentdropv1.BranchStatus_BRANCH_STATUS_READY
	case "conflict":
		return agentdropv1.BranchStatus_BRANCH_STATUS_CONFLICT
	case "merged":
		return agentdropv1.BranchStatus_BRANCH_STATUS_MERGED
	case "discarded":
		return agentdropv1.BranchStatus_BRANCH_STATUS_DISCARDED
	default:
		return agentdropv1.BranchStatus_BRANCH_STATUS_READY
	}
}

func stringToStorageTier(s string) agentdropv1.StorageTier {
	switch s {
	case "byo":
		return agentdropv1.StorageTier_STORAGE_TIER_BYO
	case "managed":
		return agentdropv1.StorageTier_STORAGE_TIER_MANAGED
	default:
		return agentdropv1.StorageTier_STORAGE_TIER_LOCAL
	}
}

func nullInt64(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// Keep unused import check clean if needed
var _ = errors.New
