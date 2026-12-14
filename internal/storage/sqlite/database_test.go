package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenDatabase(t *testing.T) {
	db, err := Open(context.Background(), ":memory:")

	require.NoError(t, err)
	require.NotNil(t, db)

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})
}

func TestOpenEmptyPath(t *testing.T) {
	db, err := Open(context.Background(), "")

	require.Error(t, err)
	require.Nil(t, db)
}

func TestSQLiteVersion(t *testing.T) {
	ctx := context.Background()

	db, err := Open(ctx, ":memory:")
	require.NoError(t, err)
	defer db.Close()

	var version string

	err = db.QueryRowContext(
		ctx,
		"SELECT sqlite_version()",
	).Scan(&version)

	require.NoError(t, err)
	require.NotEmpty(t, version)

	t.Logf("SQLite version: %s", version)
}

func TestForeignKeysEnabled(t *testing.T) {
	ctx := context.Background()

	db, err := Open(ctx, ":memory:")
	require.NoError(t, err)
	defer db.Close()

	var enabled int

	err = db.QueryRowContext(
		ctx,
		"PRAGMA foreign_keys",
	).Scan(&enabled)

	require.NoError(t, err)
	require.Equal(t, 1, enabled)
}

func TestDatabasePersistence(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sorty-test.db")

	db, err := Open(ctx, path)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE compatibility_test (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO compatibility_test (name) VALUES (?)",
		"Sorty CLI",
	)
	require.NoError(t, err)

	require.NoError(t, db.Close())

	reopened, err := Open(ctx, path)
	require.NoError(t, err)
	defer reopened.Close()

	var name string

	err = reopened.QueryRowContext(
		ctx,
		"SELECT name FROM compatibility_test WHERE id = 1",
	).Scan(&name)

	require.NoError(t, err)
	require.Equal(t, "Sorty CLI", name)
}

func TestTransactionRollback(t *testing.T) {
	ctx := context.Background()

	db, err := Open(ctx, ":memory:")
	require.NoError(t, err)
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE compatibility_test (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()

	_, err = tx.ExecContext(
		ctx,
		"INSERT INTO compatibility_test (name) VALUES (?)",
		"Temporary entry",
	)
	require.NoError(t, err)

	require.NoError(t, tx.Rollback())

	var count int

	err = db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM compatibility_test",
	).Scan(&count)

	require.NoError(t, err)
	require.Equal(t, 0, count)
}
