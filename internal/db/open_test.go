package db

import (
	"path/filepath"
	"testing"
)

func TestOpenDaemonAndMetaDB(t *testing.T) {
	dir := t.TempDir()

	ddb, err := OpenDaemonDB(dir)
	if err != nil {
		t.Fatalf("OpenDaemonDB: %v", err)
	}
	defer ddb.Close()

	var journalMode string
	if err := ddb.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("pragma journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("expected WAL mode, got %q", journalMode)
	}

	mdb, err := OpenMetaDB(filepath.Join(dir, "workspaces", "ws_test", "meta.db"))
	if err != nil {
		t.Fatalf("OpenMetaDB: %v", err)
	}
	defer mdb.Close()

	// Verify FTS5 virtual table works.
	if _, err := mdb.Exec(`INSERT INTO fts(path, title, body, file_id, version_id, folder_id) VALUES ('a.md', 'Title', 'hello agentdrop world', 'fil_1', 'ver_1', 'fld_1')`); err != nil {
		t.Fatalf("insert fts: %v", err)
	}
	var gotFileID string
	if err := mdb.QueryRow(`SELECT file_id FROM fts WHERE fts MATCH 'agentdrop'`).Scan(&gotFileID); err != nil {
		t.Fatalf("query fts: %v", err)
	}
	if gotFileID != "fil_1" {
		t.Fatalf("expected fil_1, got %q", gotFileID)
	}
}
