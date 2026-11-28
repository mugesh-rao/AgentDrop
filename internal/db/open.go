package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/daemon/*.sql
var daemonMigrationsFS embed.FS

//go:embed migrations/meta/*.sql
var metaMigrationsFS embed.FS

// OpenSQLite opens a SQLite database at path with WAL mode, foreign_keys=ON,
// busy_timeout=5000, and synchronous=NORMAL.
func OpenSQLite(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir db dir: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)", filepath.ToSlash(path))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	// WAL mode supports concurrent readers; busy_timeout(5000) serializes writers cleanly.
	db.SetMaxOpenConns(4)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite %s: %w", path, err)
	}
	return db, nil
}

// OpenDaemonDB opens and migrates ~/.agentdrop/daemon.db.
func OpenDaemonDB(dataDir string) (*sql.DB, error) {
	db, err := OpenSQLite(filepath.Join(dataDir, "daemon.db"))
	if err != nil {
		return nil, err
	}
	if err := migrate(db, daemonMigrationsFS, "migrations/daemon"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate daemon.db: %w", err)
	}
	return db, nil
}

// OpenMetaDB opens and migrates workspaces/<ws_id>/meta.db.
func OpenMetaDB(path string) (*sql.DB, error) {
	db, err := OpenSQLite(path)
	if err != nil {
		return nil, err
	}
	if err := migrate(db, metaMigrationsFS, "migrations/meta"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate meta.db: %w", err)
	}
	return db, nil
}

func migrate(db *sql.DB, embedded fs.FS, dir string) error {
	sub, err := fs.Sub(embedded, dir)
	if err != nil {
		return fmt.Errorf("sub fs %s: %w", dir, err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, sub)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}
	if _, err := provider.Up(context.Background()); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}
