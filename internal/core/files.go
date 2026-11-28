package core

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/guard"
	"github.com/agentdrop/agentdrop/internal/index"
	"github.com/agentdrop/agentdrop/internal/merge"
	"github.com/agentdrop/agentdrop/internal/storage/chunk"
	"github.com/agentdrop/agentdrop/internal/storage/crypt"
	"github.com/agentdrop/agentdrop/pkg/protocol"
	"github.com/zeebo/blake3"
)

// DetectFileKind classifies a file by extension and optional leading bytes.
func DetectFileKind(name string, head []byte) agentdropv1.FileKind {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".md", ".mdx", ".markdown", ".txt":
		return agentdropv1.FileKind_FILE_KIND_MARKDOWN
	case ".csv", ".tsv":
		return agentdropv1.FileKind_FILE_KIND_CSV
	case ".pdf":
		return agentdropv1.FileKind_FILE_KIND_PDF
	case ".pptx", ".key":
		return agentdropv1.FileKind_FILE_KIND_DECK
	case ".mp4", ".mov", ".webm", ".mkv", ".avi":
		return agentdropv1.FileKind_FILE_KIND_VIDEO
	case ".ts", ".tsx", ".js", ".jsx", ".go", ".rs", ".py", ".sql", ".json", ".jsonl", ".yaml", ".yml", ".toml", ".css", ".html":
		return agentdropv1.FileKind_FILE_KIND_CODE
	}
	if len(head) >= 4 && bytes.Equal(head[:4], []byte("%PDF")) {
		return agentdropv1.FileKind_FILE_KIND_PDF
	}
	return agentdropv1.FileKind_FILE_KIND_OTHER
}

func (e *Engine) CreateFolder(wsID, name, description string, storage agentdropv1.FolderStorage, clientID string) (*agentdropv1.SharedFolder, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("folder name is required")
	}
	if storage == agentdropv1.FolderStorage_FOLDER_STORAGE_UNSPECIFIED {
		storage = agentdropv1.FolderStorage_FOLDER_STORAGE_ON_DEMAND
	}
	storageStr := "on_demand"
	if storage == agentdropv1.FolderStorage_FOLDER_STORAGE_OFFLINE {
		storageStr = "offline"
	}

	id := db.NewID(protocol.PrefixFolder)
	hlc := ws.HLC.Now()

	fk, err := newRandomKey32()
	if err != nil {
		return nil, err
	}
	wrappedFK, err := crypt.WrapKey(e.deviceKeys.BoxPublicKey, fk)
	if err != nil {
		return nil, err
	}

	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		`INSERT INTO folders(id, name, description, owner_id, storage, key_epoch, deleted_at, hlc) VALUES (?, ?, ?, ?, ?, 1, NULL, ?)`,
		id, name, description, e.userID, storageStr, int64(hlc),
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`INSERT INTO folder_access(folder_id, actor_id, actor_type, role, path_prefix, hlc) VALUES (?, ?, 'human', 'Owner', '', ?)`,
		id, e.userID, int64(hlc),
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`INSERT INTO keys(scope, epoch, wrapped) VALUES (?, 1, ?)`, id, wrappedFK); err != nil {
		return nil, err
	}
	if err := e.recordOp(tx, ws, "ws", "folder", id, e.userID, "human", map[string]any{
		"name": name, "description": description, "owner_id": e.userID, "storage": storageStr,
	}, hlc); err != nil {
		return nil, err
	}
	auditEv, err := e.appendAuditTx(tx, ws, e.userID, "human", "share", name, "", "Created shared folder")
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	ws.mu.Lock()
	ws.keys[id] = fk
	ws.mu.Unlock()

	folder, err := e.getFolder(ws, id)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("folder", id, clientID, folder)
	ws.publishUpsert("audit", auditEv.Id, "", auditEv)
	return folder, nil
}

func (e *Engine) RenameFolder(wsID, folderID, name string) (*agentdropv1.SharedFolder, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	if err := e.requireFolderWrite(ws, folderID, e.userID, "human"); err != nil {
		return nil, err
	}
	hlc := ws.HLC.Now()
	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE folders SET name = ?, hlc = ? WHERE id = ?`, strings.TrimSpace(name), int64(hlc), folderID); err != nil {
		return nil, err
	}
	if err := e.recordOp(tx, ws, "ws", "folder", folderID, e.userID, "human", map[string]any{"name": name}, hlc); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	folder, err := e.getFolder(ws, folderID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("folder", folderID, "", folder)
	return folder, nil
}

func (e *Engine) SetFolderRole(wsID, folderID, actorID string, actorType agentdropv1.ActorType, role agentdropv1.FolderRole, pathPrefix string) (*agentdropv1.SharedFolder, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	roleStr := folderRoleToString(role)
	aTypeStr := actorTypeToString(actorType)
	hlc := ws.HLC.Now()

	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO folder_access(folder_id, actor_id, actor_type, role, path_prefix, hlc) VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(folder_id, actor_id, path_prefix) DO UPDATE SET role=excluded.role, hlc=excluded.hlc`,
		folderID, actorID, aTypeStr, roleStr, pathPrefix, int64(hlc),
	); err != nil {
		return nil, err
	}
	if err := e.recordOp(tx, ws, folderID, "folder_access", folderID+":"+actorID, e.userID, "human", map[string]any{
		"actor_id": actorID, "actor_type": aTypeStr, "role": roleStr, "path_prefix": pathPrefix,
	}, hlc); err != nil {
		return nil, err
	}
	auditEv, err := e.appendAuditTx(tx, ws, e.userID, "human", "share", folderID, "", fmt.Sprintf("Set role for %s to %s", actorID, roleStr))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	folder, err := e.getFolder(ws, folderID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("folder", folderID, "", folder)
	ws.publishUpsert("audit", auditEv.Id, "", auditEv)
	return folder, nil
}

func (e *Engine) SetFolderStorage(wsID, folderID string, storage agentdropv1.FolderStorage) (*agentdropv1.SharedFolder, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	storageStr := "on_demand"
	if storage == agentdropv1.FolderStorage_FOLDER_STORAGE_OFFLINE {
		storageStr = "offline"
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE folders SET storage = ?, hlc = ? WHERE id = ?`, storageStr, int64(hlc), folderID); err != nil {
		return nil, err
	}
	folder, err := e.getFolder(ws, folderID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("folder", folderID, "", folder)
	return folder, nil
}

func (e *Engine) DeleteFolder(wsID, folderID string) error {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	hlc := ws.HLC.Now()
	tx, err := ws.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE folders SET deleted_at = ?, hlc = ? WHERE id = ?`, now, int64(hlc), folderID); err != nil {
		return err
	}
	if err := e.recordOp(tx, ws, "ws", "folder", folderID, e.userID, "human", map[string]any{"deleted_at": now}, hlc); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	ws.publishRemove("folder", folderID)
	return nil
}

// ImportPaths imports local files or directories into a shared folder.
func (e *Engine) ImportPaths(ctx context.Context, wsID, folderID string, paths []string, note, assignToID, assignNote, clientID string) ([]*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	if err := e.requireFolderWrite(ws, folderID, e.userID, "human"); err != nil {
		return nil, err
	}

	var imported []*agentdropv1.DriveFile
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("stat %q: %w", p, err)
		}
		if info.IsDir() {
			base := filepath.Dir(p)
			err := filepath.WalkDir(p, func(cur string, d os.DirEntry, werr error) error {
				if werr != nil || d.IsDir() {
					return werr
				}
				rel, _ := filepath.Rel(base, cur)
				data, rerr := os.ReadFile(cur)
				if rerr != nil {
					return rerr
				}
				df, cerr := e.CommitFileBytes(ctx, wsID, folderID, filepath.ToSlash(rel), data, e.userID, "human", note, "", clientID, nil)
				if cerr != nil {
					return cerr
				}
				imported = append(imported, df)
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else {
			data, err := os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			df, err := e.CommitFileBytes(ctx, wsID, folderID, filepath.Base(p), data, e.userID, "human", note, "", clientID, nil)
			if err != nil {
				return nil, err
			}
			imported = append(imported, df)
			if assignToID != "" {
				_, _ = e.Assign(wsID, "file", df.Id, assignToID, agentdropv1.ActorType_ACTOR_TYPE_HUMAN, assignNote, agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_IN_PROGRESS, 0, "")
			}
		}
	}
	return imported, nil
}

// CommitFileBytes is the single write path for committing a new file version
// (used by UI Upload/ImportPaths, fsync, MCP, and ACP).
func (e *Engine) CommitFileBytes(
	ctx context.Context,
	wsID, folderID, relPath string,
	data []byte,
	authorID, authorType, note, branchID, clientID string,
	readSources []SourceRef,
) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	relPath = strings.TrimPrefix(filepath.ToSlash(relPath), "/")
	if relPath == "" {
		return nil, errors.New("file path is required")
	}
	if err := e.requireFolderWrite(ws, folderID, authorID, authorType); err != nil {
		return nil, err
	}

	// Run guardrails before committing.
	if authorType == "agent" {
		if err := guard.CheckBloat(relPath, int64(len(data)), 0); err != nil {
			_ = e.recordBlockedAudit(ws, authorID, authorType, relPath, err.Error())
			return nil, err
		}
		if e.getWorkspacePolicyBool(ws, "circuit_breaker", true) {
			if err := e.breaker.RecordWrite(authorID, int64(len(data)), 1, 0); err != nil {
				_ = e.recordBlockedAudit(ws, authorID, authorType, relPath, err.Error())
				return nil, err
			}
		}
	}
	if e.getWorkspacePolicyBool(ws, "secret_scanner", true) && isTextLike(relPath, data) {
		if findings := guard.ScanSecrets(data, nil); len(findings) > 0 {
			msg := fmt.Sprintf("Secret scanner blocked write: %s (line %d)", findings[0].Rule, findings[0].Line)
			_ = e.recordBlockedAudit(ws, authorID, authorType, relPath, msg)
			return nil, errors.New(msg)
		}
	}

	// Chunk and store content in CAS.
	var chunks []chunk.Chunk
	if err := chunk.Split(bytes.NewReader(data), func(c chunk.Chunk) error {
		if _, err := ws.Chunks.Put(c.Data); err != nil {
			return err
		}
		chunks = append(chunks, c)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("chunk file: %w", err)
	}

	planfenceAlerts := e.getWorkspacePolicyBool(ws, "planfence_alerts", true)
	wholeHash := blake3.Sum256(data)
	kind := DetectFileKind(relPath, data)
	kindStr := fileKindToString(kind)
	now := time.Now().UnixMilli()
	hlc := ws.HLC.Now()
	verID := db.NewID(protocol.PrefixVersion)

	tx, err := ws.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var fileID string
	var headVer sql.NullString
	err = tx.QueryRow(`SELECT id, head_version FROM files WHERE folder_id = ? AND path = ? AND deleted_at IS NULL`, folderID, relPath).
		Scan(&fileID, &headVer)
	if err == sql.ErrNoRows {
		fileID = db.NewID(protocol.PrefixFile)
		if _, err := tx.Exec(
			`INSERT INTO files(id, folder_id, path, kind, owner_id, head_version, status, pinned, deleted_at, hlc) VALUES (?, ?, ?, ?, ?, NULL, 'current', 0, NULL, ?)`,
			fileID, folderID, relPath, kindStr, authorID, int64(hlc),
		); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	parents := []string{}
	if headVer.Valid && headVer.String != "" {
		parents = append(parents, headVer.String)
	}
	parentsJSON, _ := json.Marshal(parents)

	if _, err := tx.Exec(
		`INSERT INTO versions(id, file_id, parent_ids, content_hash, size_bytes, author_id, author_type, branch_id, note, created_at, hlc) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		verID, fileID, string(parentsJSON), wholeHash[:], int64(len(data)), authorID, authorType, nullIfEmpty(branchID), note, now, int64(hlc),
	); err != nil {
		return nil, err
	}

	for seq, c := range chunks {
		if _, err := tx.Exec(
			`INSERT INTO chunks(hash, size, local, remote_state, refcount, last_used) VALUES (?, ?, 1, 'none', 1, ?)
			 ON CONFLICT(hash) DO UPDATE SET local=1, refcount=chunks.refcount+1, last_used=excluded.last_used`,
			c.Hash[:], len(c.Data), now,
		); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(
			`INSERT INTO version_chunks(version_id, seq, chunk_hash, offset, length) VALUES (?, ?, ?, ?, ?)`,
			verID, seq, c.Hash[:], c.Offset, len(c.Data),
		); err != nil {
			return nil, err
		}
	}

	if branchID == "" {
		if _, err := tx.Exec(`UPDATE files SET head_version = ?, status = 'current', hlc = ? WHERE id = ?`, verID, int64(hlc), fileID); err != nil {
			return nil, err
		}
	}

	for _, src := range readSources {
		if src.FileID == fileID {
			continue
		}
		_, _ = tx.Exec(
			`INSERT INTO dependencies(output_version, source_file, source_version, how) VALUES (?, ?, ?, ?)
			 ON CONFLICT(output_version, source_file) DO UPDATE SET source_version=excluded.source_version`,
			verID, src.FileID, src.VersionID, src.How,
		)
	}

	// Planfence staleness propagation: flag outputs whose dependency points to an older version of fileID.
	var staleIDs []string
	if branchID == "" {
		depRows, derr := tx.Query(
			`SELECT DISTINCT f.id FROM dependencies d
			 JOIN files f ON f.head_version = d.output_version
			 WHERE d.source_file = ? AND d.source_version != ? AND f.deleted_at IS NULL`,
			fileID, verID,
		)
		if derr == nil {
			for depRows.Next() {
				var outFileID string
				if depRows.Scan(&outFileID) == nil {
					staleIDs = append(staleIDs, outFileID)
				}
			}
			depRows.Close()
		}
		for _, outID := range staleIDs {
			_, _ = tx.Exec(`UPDATE files SET status = 'needs_review', hlc = ? WHERE id = ?`, int64(hlc), outID)
		}
	}

	if err := e.recordOp(tx, ws, folderID, "version", verID, authorID, authorType, map[string]any{
		"file_id": fileID, "path": relPath, "size": len(data), "branch_id": branchID,
	}, hlc); err != nil {
		return nil, err
	}

	auditEv, err := e.appendAuditTx(tx, ws, authorID, authorType, "write", relPath, shortHashHex(wholeHash[:]), note)
	if err != nil {
		return nil, err
	}
	actEv, err := e.appendActivityTx(tx, ws, authorID, authorType, "dropped", relPath, int64(len(data)))
	if err != nil {
		return nil, err
	}

	var staleNotif *agentdropv1.Notification
	if len(staleIDs) > 0 && planfenceAlerts {
		staleNotif, _ = e.appendNotificationTx(tx, "stale", "Source updated", fmt.Sprintf("%s changed; %d derived file(s) need review.", relPath, len(staleIDs)), "/files", "warn")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Index for keyword & semantic search.
	if isTextLike(relPath, data) {
		_ = index.IndexFile(ctx, ws.DB, fileID, verID, folderID, relPath, filepath.Base(relPath), string(data), kindStr)
	} else {
		_ = index.IndexFile(ctx, ws.DB, fileID, verID, folderID, relPath, filepath.Base(relPath), "", kindStr)
	}

	df, err := e.getDriveFile(ws, fileID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("file", fileID, clientID, df)
	ws.publishUpsert("audit", auditEv.Id, "", auditEv)
	ws.publishUpsert("activity", actEv.Id, "", actEv)
	if staleNotif != nil {
		ws.publishUpsert("notification", staleNotif.Id, "", staleNotif)
	}
	for _, outID := range staleIDs {
		if outFile, ferr := e.getDriveFile(ws, outID); ferr == nil {
			ws.publishUpsert("file", outID, "", outFile)
		}
	}
	return df, nil
}

type SourceRef struct {
	FileID    string
	VersionID string
	How       string
}

func (e *Engine) ReadVersionBytes(ws *WorkspaceHandle, versionID string) ([]byte, error) {
	rows, err := ws.DB.Query(`SELECT chunk_hash FROM version_chunks WHERE version_id = ? ORDER BY seq ASC`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var buf bytes.Buffer
	for rows.Next() {
		var hBytes []byte
		if err := rows.Scan(&hBytes); err != nil {
			return nil, err
		}
		var h chunk.Hash
		copy(h[:], hBytes)
		data, err := ws.Chunks.Get(h)
		if err != nil {
			return nil, err
		}
		buf.Write(data)
	}
	return buf.Bytes(), rows.Err()
}

func (e *Engine) ListFiles(wsID, folderID string) ([]*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	q := `SELECT id FROM files WHERE deleted_at IS NULL`
	var args []any
	if folderID != "" {
		q += ` AND folder_id = ?`
		args = append(args, folderID)
	}
	q += ` ORDER BY hlc DESC`
	rows, err := ws.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.DriveFile
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			if df, err := e.getDriveFile(ws, id); err == nil {
				out = append(out, df)
			}
		}
	}
	return out, rows.Err()
}

func (e *Engine) GetFile(wsID, fileID string) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	return e.getDriveFile(ws, fileID)
}

func (e *Engine) ListVersions(wsID, fileID string) ([]*agentdropv1.FileVersion, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	return e.getFileVersions(ws, fileID)
}

func (e *Engine) RestoreVersion(ctx context.Context, wsID, fileID, versionID string) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	var folderID, path string
	if err := ws.DB.QueryRow(`SELECT folder_id, path FROM files WHERE id = ?`, fileID).Scan(&folderID, &path); err != nil {
		return nil, err
	}
	data, err := e.ReadVersionBytes(ws, versionID)
	if err != nil {
		return nil, err
	}
	return e.CommitFileBytes(ctx, wsID, folderID, path, data, e.userID, "human", "Restored previous version", "", "", nil)
}

func (e *Engine) MarkCurrent(wsID, fileID string) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE files SET status = 'current', hlc = ? WHERE id = ?`, int64(hlc), fileID); err != nil {
		return nil, err
	}
	df, err := e.getDriveFile(ws, fileID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("file", fileID, "", df)
	return df, nil
}

func (e *Engine) RenameFile(wsID, fileID, newName string) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	var oldPath string
	if err := ws.DB.QueryRow(`SELECT path FROM files WHERE id = ?`, fileID).Scan(&oldPath); err != nil {
		return nil, err
	}
	dir := filepath.ToSlash(filepath.Dir(oldPath))
	newPath := strings.TrimSpace(newName)
	if dir != "." && dir != "" {
		newPath = dir + "/" + newPath
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE files SET path = ?, hlc = ? WHERE id = ?`, newPath, int64(hlc), fileID); err != nil {
		return nil, err
	}
	df, err := e.getDriveFile(ws, fileID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("file", fileID, "", df)
	return df, nil
}

func (e *Engine) MoveFile(wsID, fileID, targetFolderID, targetPath string) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE files SET folder_id = ?, path = ?, hlc = ? WHERE id = ?`, targetFolderID, strings.TrimPrefix(filepath.ToSlash(targetPath), "/"), int64(hlc), fileID); err != nil {
		return nil, err
	}
	df, err := e.getDriveFile(ws, fileID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("file", fileID, "", df)
	return df, nil
}

func (e *Engine) DeleteFile(wsID, fileID string) error {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	hlc := ws.HLC.Now()
	tx, err := ws.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var path string
	_ = tx.QueryRow(`SELECT path FROM files WHERE id = ?`, fileID).Scan(&path)
	if _, err := tx.Exec(`UPDATE files SET deleted_at = ?, hlc = ? WHERE id = ?`, now, int64(hlc), fileID); err != nil {
		return err
	}
	auditEv, err := e.appendAuditTx(tx, ws, e.userID, "human", "delete", path, "", "Moved to trash")
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	ws.publishRemove("file", fileID)
	ws.publishUpsert("audit", auditEv.Id, "", auditEv)
	return nil
}

func (e *Engine) ListTrash(wsID string) ([]*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	rows, err := ws.DB.Query(`SELECT id FROM files WHERE deleted_at IS NOT NULL ORDER BY deleted_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*agentdropv1.DriveFile
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			if df, err := e.getDriveFile(ws, id); err == nil {
				out = append(out, df)
			}
		}
	}
	return out, rows.Err()
}

func (e *Engine) RestoreFile(wsID, fileID string) (*agentdropv1.DriveFile, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	hlc := ws.HLC.Now()
	if _, err := ws.DB.Exec(`UPDATE files SET deleted_at = NULL, hlc = ? WHERE id = ?`, int64(hlc), fileID); err != nil {
		return nil, err
	}
	df, err := e.getDriveFile(ws, fileID)
	if err != nil {
		return nil, err
	}
	ws.publishUpsert("file", fileID, "", df)
	return df, nil
}

func (e *Engine) CompareVersions(wsID, fileID, verA, verB string) (string, []*agentdropv1.DiffLine, string, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return "", nil, "", err
	}
	aBytes, err := e.ReadVersionBytes(ws, verA)
	if err != nil {
		return "", nil, "", err
	}
	bBytes, err := e.ReadVersionBytes(ws, verB)
	if err != nil {
		return "", nil, "", err
	}
	if !isTextLike("", aBytes) || !isTextLike("", bBytes) {
		return "binary", nil, fmt.Sprintf("Binary size changed from %d B to %d B", len(aBytes), len(bBytes)), nil
	}
	diff := merge.ComputeDiff(string(aBytes), string(bBytes))
	lines := make([]*agentdropv1.DiffLine, 0, len(diff))
	for _, d := range diff {
		lines = append(lines, &agentdropv1.DiffLine{Type: string(d.Type), Text: d.Text})
	}
	return "text", lines, fmt.Sprintf("%d diff lines", len(lines)), nil
}

func (e *Engine) OpenFile(wsID, fileID string) (string, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return "", err
	}
	var path, headVer string
	if err := ws.DB.QueryRow(`SELECT path, COALESCE(head_version,'') FROM files WHERE id = ?`, fileID).Scan(&path, &headVer); err != nil {
		return "", err
	}
	if headVer == "" {
		return "", errors.New("file has no committed version")
	}
	data, err := e.ReadVersionBytes(ws, headVer)
	if err != nil {
		return "", err
	}
	outPath := filepath.Join(ws.Dir, "tmp", filepath.Base(path))
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func (e *Engine) Search(ctx context.Context, wsID, query, folderID, mode string, limit int) ([]*agentdropv1.SearchHit, error) {
	ws, err := e.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var allowedFolders []string
	if folderID != "" {
		allowedFolders = []string{folderID}
	} else {
		rows, err := ws.DB.Query(`SELECT id FROM folders WHERE deleted_at IS NULL`)
		if err == nil {
			for rows.Next() {
				var fid string
				if rows.Scan(&fid) == nil {
					allowedFolders = append(allowedFolders, fid)
				}
			}
			rows.Close()
		}
	}
	if len(allowedFolders) == 0 {
		return nil, nil
	}
	hits, err := index.SearchHybrid(ctx, ws.DB, query, nil, allowedFolders, mode, limit)
	if err != nil {
		return nil, err
	}
	out := make([]*agentdropv1.SearchHit, 0, len(hits))
	for i, h := range hits {
		out = append(out, &agentdropv1.SearchHit{
			Id:       fmt.Sprintf("hit_%d_%s", i, h.FileID),
			FileId:   h.FileID,
			FileName: filepath.Base(h.Path),
			Path:     h.Path,
			Kind:     DetectFileKind(h.Path, nil),
			Line:     int32(h.Line),
			Snippet:  h.Snippet,
			Match:    h.Match,
			Status:   agentdropv1.FileStatus_FILE_STATUS_CURRENT,
			Heading:  h.Heading,
			Score:    h.Score,
		})
	}
	return out, nil
}

func (e *Engine) getFolder(ws *WorkspaceHandle, id string) (*agentdropv1.SharedFolder, error) {
	var name, desc, ownerID, storage string
	var epoch int32
	if err := ws.DB.QueryRow(`SELECT name, COALESCE(description,''), owner_id, storage, key_epoch FROM folders WHERE id = ?`, id).
		Scan(&name, &desc, &ownerID, &storage, &epoch); err != nil {
		return nil, err
	}
	st := agentdropv1.FolderStorage_FOLDER_STORAGE_ON_DEMAND
	if storage == "offline" {
		st = agentdropv1.FolderStorage_FOLDER_STORAGE_OFFLINE
	}
	rows, err := ws.DB.Query(`SELECT actor_id, actor_type, role, path_prefix FROM folder_access WHERE folder_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rawAccess [][4]string
	for rows.Next() {
		var aID, aType, role, prefix string
		if rows.Scan(&aID, &aType, &role, &prefix) == nil {
			rawAccess = append(rawAccess, [4]string{aID, aType, role, prefix})
		}
	}
	rows.Close()
	var access []*agentdropv1.FolderAccessEntry
	for _, r := range rawAccess {
		aName := e.resolveActorName(ws, r[0])
		access = append(access, &agentdropv1.FolderAccessEntry{
			Id:         r[0],
			Name:       aName,
			Type:       parseActorType(r[1]),
			Initials:   computeInitials(aName),
			Role:       stringToFolderRole(r[2]),
			PathPrefix: r[3],
		})
	}
	return &agentdropv1.SharedFolder{
		Id:          id,
		Name:        name,
		Owner:       e.resolveActorName(ws, ownerID),
		Storage:     st,
		Encrypted:   true,
		Description: desc,
		Access:      access,
		KeyEpoch:    epoch,
	}, nil
}

func (e *Engine) getDriveFile(ws *WorkspaceHandle, fileID string) (*agentdropv1.DriveFile, error) {
	var folderID, path, kind, ownerID, status string
	var headVer sql.NullString
	var pinned int
	var deletedAt sql.NullInt64
	if err := ws.DB.QueryRow(
		`SELECT folder_id, path, kind, owner_id, head_version, status, pinned, deleted_at FROM files WHERE id = ?`, fileID,
	).Scan(&folderID, &path, &kind, &ownerID, &headVer, &status, &pinned, &deletedAt); err != nil {
		return nil, err
	}

	versions, _ := e.getFileVersions(ws, fileID)
	var sizeBytes, updatedAtMs int64
	if len(versions) > 0 {
		sizeBytes = versions[0].SizeBytes
		updatedAtMs = versions[0].CreatedAtMs
	}

	var assignedTo string
	_ = ws.DB.QueryRow(`SELECT assignee_id FROM assignments WHERE target_type='file' AND target_id=? ORDER BY updated_at DESC LIMIT 1`, fileID).Scan(&assignedTo)

	var deps []*agentdropv1.SourceDependency
	var warning string
	if headVer.Valid && headVer.String != "" {
		dRows, derr := ws.DB.Query(
			`SELECT d.source_file, d.source_version, f.path, COALESCE(f.head_version,'') FROM dependencies d
			 JOIN files f ON f.id = d.source_file WHERE d.output_version = ?`, headVer.String,
		)
		if derr == nil {
			for dRows.Next() {
				var sFile, sVer, sPath, sHead string
				if dRows.Scan(&sFile, &sVer, &sPath, &sHead) == nil {
					depStatus := "Current"
					if sHead != "" && sHead != sVer {
						depStatus = "Updated since this draft"
						if warning == "" {
							warning = fmt.Sprintf("Built from an older version of %s", filepath.Base(sPath))
						}
					}
					deps = append(deps, &agentdropv1.SourceDependency{
						Id:     sFile,
						Name:   filepath.Base(sPath),
						Status: depStatus,
					})
				}
			}
			dRows.Close()
		}
	}

	return &agentdropv1.DriveFile{
		Id:                   fileID,
		FolderId:             folderID,
		Name:                 filepath.Base(path),
		Path:                 path,
		Kind:                 stringToFileKind(kind),
		Owner:                e.resolveActorName(ws, ownerID),
		Status:               stringToFileStatus(status),
		SizeBytes:            sizeBytes,
		UpdatedAtMs:          updatedAtMs,
		AssignedToId:         assignedTo,
		SourceDependencies:   deps,
		SourceChangedWarning: warning,
		Versions:             versions,
		Pinned:               pinned == 1,
		DeletedAtMs:          deletedAt.Int64,
	}, nil
}

func (e *Engine) getFileVersions(ws *WorkspaceHandle, fileID string) ([]*agentdropv1.FileVersion, error) {
	rows, err := ws.DB.Query(
		`SELECT id, content_hash, size_bytes, author_id, author_type, COALESCE(branch_id,''), COALESCE(note,''), created_at
		 FROM versions WHERE file_id = ? ORDER BY created_at DESC, rowid DESC`, fileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*agentdropv1.FileVersion
	for rows.Next() {
		var id, aID, aType, bID, note string
		var hash []byte
		var size, createdAt int64
		if rows.Scan(&id, &hash, &size, &aID, &aType, &bID, &note, &createdAt) == nil {
			list = append(list, &agentdropv1.FileVersion{
				Id:          id,
				CreatedAtMs: createdAt,
				Author:      e.resolveActorName(ws, aID),
				AuthorType:  parseActorType(aType),
				Note:        note,
				SizeBytes:   size,
				ContentHash: hash,
				BranchId:    bID,
			})
		}
	}
	total := len(list)
	for i := range list {
		list[i].Version = fmt.Sprintf("v%d", total-i)
	}
	return list, rows.Err()
}

func (e *Engine) requireFolderWrite(ws *WorkspaceHandle, folderID, actorID, actorType string) error {
	var role string
	err := ws.DB.QueryRow(`SELECT role FROM folder_access WHERE folder_id = ? AND actor_id = ? LIMIT 1`, folderID, actorID).Scan(&role)
	if err == sql.ErrNoRows {
		// Workspace owner or local user fallback if folder was created by them
		var ownerID string
		if ws.DB.QueryRow(`SELECT owner_id FROM folders WHERE id = ?`, folderID).Scan(&ownerID) == nil && ownerID == actorID {
			return nil
		}
		if actorType == "human" && actorID == e.userID {
			return nil
		}
		return fmt.Errorf("you don't have access to this folder")
	}
	if err != nil {
		return err
	}
	if strings.EqualFold(role, "Read only") {
		return fmt.Errorf("you can't edit this folder (Read only)")
	}
	return nil
}

func (e *Engine) recordBlockedAudit(ws *WorkspaceHandle, actorID, actorType, target, detail string) error {
	tx, err := ws.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ev, err := e.appendAuditTx(tx, ws, actorID, actorType, "blocked", target, "", detail)
	if err != nil {
		return err
	}
	notif, _ := e.appendNotificationTx(tx, "blocked", "Write blocked by guardrail", detail, "/audit", "warn")
	if err := tx.Commit(); err != nil {
		return err
	}
	ws.publishUpsert("audit", ev.Id, "", ev)
	if notif != nil {
		ws.publishUpsert("notification", notif.Id, "", notif)
	}
	return nil
}

func isTextLike(path string, data []byte) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".md", ".txt", ".csv", ".tsv", ".json", ".jsonl", ".ts", ".tsx", ".js", ".jsx", ".go", ".rs", ".py", ".sql", ".yaml", ".yml", ".toml", ".css", ".html":
		return true
	}
	sample := data
	if len(sample) > 512 {
		sample = sample[:512]
	}
	return !bytes.ContainsRune(sample, 0)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func folderRoleToString(r agentdropv1.FolderRole) string {
	switch r {
	case agentdropv1.FolderRole_FOLDER_ROLE_OWNER:
		return "Owner"
	case agentdropv1.FolderRole_FOLDER_ROLE_CAN_EDIT:
		return "Can edit"
	case agentdropv1.FolderRole_FOLDER_ROLE_SCOPED_ACCESS:
		return "Scoped access"
	case agentdropv1.FolderRole_FOLDER_ROLE_READ_ONLY:
		return "Read only"
	default:
		return "Can edit"
	}
}

func stringToFolderRole(s string) agentdropv1.FolderRole {
	switch strings.ToLower(s) {
	case "owner":
		return agentdropv1.FolderRole_FOLDER_ROLE_OWNER
	case "can edit":
		return agentdropv1.FolderRole_FOLDER_ROLE_CAN_EDIT
	case "scoped access":
		return agentdropv1.FolderRole_FOLDER_ROLE_SCOPED_ACCESS
	case "read only":
		return agentdropv1.FolderRole_FOLDER_ROLE_READ_ONLY
	default:
		return agentdropv1.FolderRole_FOLDER_ROLE_CAN_EDIT
	}
}

func actorTypeToString(t agentdropv1.ActorType) string {
	if t == agentdropv1.ActorType_ACTOR_TYPE_AGENT {
		return "agent"
	}
	return "human"
}

func fileKindToString(k agentdropv1.FileKind) string {
	switch k {
	case agentdropv1.FileKind_FILE_KIND_FOLDER:
		return "folder"
	case agentdropv1.FileKind_FILE_KIND_MARKDOWN:
		return "markdown"
	case agentdropv1.FileKind_FILE_KIND_DECK:
		return "deck"
	case agentdropv1.FileKind_FILE_KIND_VIDEO:
		return "video"
	case agentdropv1.FileKind_FILE_KIND_CSV:
		return "csv"
	case agentdropv1.FileKind_FILE_KIND_PDF:
		return "pdf"
	case agentdropv1.FileKind_FILE_KIND_CODE:
		return "code"
	default:
		return "other"
	}
}

func stringToFileKind(s string) agentdropv1.FileKind {
	switch s {
	case "folder":
		return agentdropv1.FileKind_FILE_KIND_FOLDER
	case "markdown":
		return agentdropv1.FileKind_FILE_KIND_MARKDOWN
	case "deck":
		return agentdropv1.FileKind_FILE_KIND_DECK
	case "video":
		return agentdropv1.FileKind_FILE_KIND_VIDEO
	case "csv":
		return agentdropv1.FileKind_FILE_KIND_CSV
	case "pdf":
		return agentdropv1.FileKind_FILE_KIND_PDF
	case "code":
		return agentdropv1.FileKind_FILE_KIND_CODE
	default:
		return agentdropv1.FileKind_FILE_KIND_OTHER
	}
}

func stringToFileStatus(s string) agentdropv1.FileStatus {
	switch s {
	case "current":
		return agentdropv1.FileStatus_FILE_STATUS_CURRENT
	case "on_demand":
		return agentdropv1.FileStatus_FILE_STATUS_ON_DEMAND
	case "needs_review":
		return agentdropv1.FileStatus_FILE_STATUS_NEEDS_REVIEW
	case "superseded":
		return agentdropv1.FileStatus_FILE_STATUS_SUPERSEDED
	case "conflict":
		return agentdropv1.FileStatus_FILE_STATUS_CONFLICT
	default:
		return agentdropv1.FileStatus_FILE_STATUS_CURRENT
	}
}

func readAllLimited(r io.Reader, max int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, max+1))
}
