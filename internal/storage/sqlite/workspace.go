package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	fs "github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

//go:embed migrations/001_workspace.sql
var initialSchema string

//go:embed migrations/002_undo.sql
var undoSchema string

type Workspace struct{ db *sql.DB }

var _ fs.Store = (*Workspace)(nil)

// Initialize creates the schema and demo together, once. The caller owns db.
func Initialize(ctx context.Context, db *sql.DB) (*Workspace, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return nil, err
	}
	switch version {
	case 0:
		if _, err = tx.ExecContext(ctx, initialSchema); err != nil {
			return nil, fmt.Errorf("create virtual filesystem: %w", err)
		}
		if err = seed(ctx, tx); err != nil {
			return nil, fmt.Errorf("initialize demo: %w", err)
		}
		fallthrough
	case 1:
		if _, err = tx.ExecContext(ctx, undoSchema); err != nil {
			return nil, fmt.Errorf("create sort journal: %w", err)
		}
		if _, err = tx.ExecContext(ctx, "PRAGMA user_version=2"); err != nil {
			return nil, err
		}
	case 2:
	default:
		return nil, fmt.Errorf("unsupported workspace version %d", version)
	}
	if _, err = lookup(ctx, tx, "/"); err != nil {
		return nil, fmt.Errorf("check virtual root: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &Workspace{db: db}, nil
}

func seed(ctx context.Context, tx *sql.Tx) error {
	now := time.Now().UTC().UnixNano()
	if _, err := tx.ExecContext(ctx, "INSERT INTO nodes VALUES(1,NULL,'/','/','directory',0,?,?)", now, now); err != nil {
		return err
	}
	for _, name := range []string{"Downloads", "Documents", "Pictures", "Projects"} {
		if _, err := insert(ctx, tx, fs.RootID, name, fs.KindDirectory, nil); err != nil {
			return err
		}
	}
	downloads, err := lookup(ctx, tx, "/Downloads")
	if err != nil {
		return err
	}
	// These are tiny offline text placeholders, including the media samples.
	for _, name := range []string{"Beach.png", "Sunset.jpg", "Lecture Notes.pdf", "Budget.csv", "Demo.mp4", "Archive.zip", "Ideas.txt", "main.go"} {
		if _, err = insert(ctx, tx, downloads.ID, name, fs.KindFile, []byte("Sorty virtual sample: "+name+"\n")); err != nil {
			return err
		}
	}
	return nil
}
