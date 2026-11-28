// Package index extracts and searches file passages in a workspace's meta.db.
package index

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

type queryDB interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// IndexFile replaces the file's searchable contents and acknowledges its exact
// queue entry on success. Pass an embedder to store vectors with the text.
// If filePath is empty, the metadata path is used to detect the file format.
// Jobs for missing, deleted, or superseded files are ignored.
func IndexFile(ctx context.Context, db *sql.DB, fileID, versionID, folderID, filePath, title, content, kind string, embedders ...Embedder) error {
	if len(embedders) > 1 {
		return fmt.Errorf("index file: expected at most one embedder")
	}
	currentPath, err := currentFilePath(ctx, db, fileID, versionID, folderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read file metadata for indexing: %w", err)
	}
	if filePath == "" {
		filePath = currentPath
	}
	passages := splitPassages(filePath, content, kind)
	var embeddings [][]byte
	var model *string
	if len(embedders) > 0 && embedders[0] != nil && len(passages) > 0 {
		embedder := embedders[0]
		modelID := embedder.ModelID()
		model = &modelID
		embeddings = make([][]byte, len(passages))
		for i, passage := range passages {
			input := passage.Text
			if passage.Heading != "" {
				input = passage.Heading + "\n\n" + input
			}
			vector, err := embedder.Embed(ctx, input)
			if err != nil {
				return fmt.Errorf("embed passage %d: %w", i, err)
			}
			if vectorNorm(vector) == 0 || (i > 0 && len(vector)*4 != len(embeddings[0])) {
				return fmt.Errorf("embed passage %d: invalid embedding vector", i)
			}
			embeddings[i] = encodeVector(vector)
		}
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin index update: %w", err)
	}
	defer tx.Rollback()
	// Check again after embedding, which happens outside the write transaction.
	currentPath, err = currentFilePath(ctx, tx, fileID, versionID, folderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("recheck file metadata for indexing: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM fts WHERE file_id = ?`, fileID); err != nil {
		return fmt.Errorf("replace file's keyword index: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM passages WHERE file_id = ?`, fileID); err != nil {
		return fmt.Errorf("replace file's passages: %w", err)
	}
	if err := insertPassages(ctx, tx, fileID, versionID, folderID, currentPath, title, passages, model, embeddings); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM index_queue WHERE file_id = ? AND version_id = ? AND folder_id = ?`, fileID, versionID, folderID); err != nil {
		return fmt.Errorf("acknowledge index job: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit index update: %w", err)
	}
	return nil
}

func currentFilePath(ctx context.Context, db queryDB, fileID, versionID, folderID string) (string, error) {
	var path string
	err := db.QueryRowContext(ctx, `
		SELECT f.path FROM files f JOIN folders d ON d.id = f.folder_id
		WHERE f.id = ? AND (f.head_version IS NULL OR f.head_version = ?) AND f.folder_id = ?
		  AND f.deleted_at IS NULL AND d.deleted_at IS NULL`, fileID, versionID, folderID).Scan(&path)
	return path, err
}

func insertPassages(ctx context.Context, tx *sql.Tx, fileID, versionID, folderID, path, title string, passages []Passage, model *string, embeddings [][]byte) error {
	if len(passages) == 0 {
		_, err := tx.ExecContext(ctx, `INSERT INTO fts(path, title, body, file_id, version_id, folder_id) VALUES (?, ?, '', ?, ?, ?)`, path, title, fileID, versionID, folderID)
		if err != nil {
			return fmt.Errorf("index file path: %w", err)
		}
		return nil
	}

	// Use the passage ID as the FTS rowid, skipping IDs used by older FTS-only rows.
	var lastID int64
	if err := tx.QueryRowContext(ctx, `SELECT max(0, coalesce((SELECT max(id) FROM passages), 0), coalesce((SELECT max(rowid) FROM fts), 0))`).Scan(&lastID); err != nil {
		return fmt.Errorf("allocate passage IDs: %w", err)
	}
	if int64(len(passages)) > math.MaxInt64-lastID {
		return fmt.Errorf("allocate passage IDs: SQLite rowid limit reached")
	}
	for i, passage := range passages {
		id := lastID + int64(i) + 1
		var embedding any
		if embeddings != nil {
			embedding = embeddings[i]
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO passages(id, file_id, version_id, folder_id, ord, heading, start_line, end_line, text, model, embedding)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, fileID, versionID, folderID, i,
			passage.Heading, passage.StartLine, passage.EndLine, passage.Text, model, embedding); err != nil {
			return fmt.Errorf("store passage %d: %w", i, err)
		}
		ftsTitle := strings.TrimSpace(title + "\n" + passage.Heading)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO fts(rowid, path, title, body, file_id, version_id, folder_id)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, id, path, ftsTitle, passage.Text, fileID, versionID, folderID); err != nil {
			return fmt.Errorf("index passage %d: %w", i, err)
		}
	}
	return nil
}

func encodeVector(vector []float32) []byte {
	blob := make([]byte, 4*len(vector))
	for i, value := range vector {
		binary.LittleEndian.PutUint32(blob[i*4:], math.Float32bits(value))
	}
	return blob
}

func vectorNorm(vector []float32) float64 {
	var squares float64
	for _, value := range vector {
		v := float64(value)
		squares += v * v
	}
	if math.IsNaN(squares) || math.IsInf(squares, 0) {
		return 0
	}
	return math.Sqrt(squares)
}
