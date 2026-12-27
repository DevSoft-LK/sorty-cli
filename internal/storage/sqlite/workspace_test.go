package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	fs "github.com/DevSoft-LK/sorty-cli/internal/filesystem"
	"github.com/stretchr/testify/require"
)

func TestUpgradeWorkspaceForUndo(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "legacy.db"))
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(initialSchema)
	require.NoError(t, err)
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, seed(ctx, tx))
	_, err = tx.Exec("PRAGMA user_version=1")
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	legacy := &Workspace{db: db}
	n, err := legacy.CreateFile(ctx, "/Projects/keep.txt", []byte("keep"))
	require.NoError(t, err)
	w, err := Initialize(ctx, db)
	require.NoError(t, err)
	got, err := w.Stat(ctx, "/Projects/keep.txt")
	require.NoError(t, err)
	require.Equal(t, n, got)
	result, err := w.UndoSort(ctx)
	require.NoError(t, err)
	require.Zero(t, result.Restored)
}

func TestWorkspace(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	file := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(ctx, file)
	require.NoError(t, err)
	defer db.Close()
	w, err := Initialize(ctx, db)
	require.NoError(t, err)
	root, err := w.Stat(ctx, "/")
	require.NoError(t, err)
	require.Equal(t, fs.NewRoot(root.CreatedAt), root)
	var parent any
	require.NoError(t, db.QueryRow("SELECT parent_id FROM nodes WHERE id=1").Scan(&parent))
	require.Nil(t, parent)
	entries, err := w.List(ctx, "dOwNLoAds")
	require.NoError(t, err)
	require.Len(t, entries, 8)
	r := registry.New()
	require.NoError(t, handlers.RegisterFilesystem(r, w))
	d := dispatcher.New(r)
	require.Contains(t, d.Execute(ctx, "ls").Lines, "Downloads/")
	require.Len(t, d.Execute(ctx, "ls Downloads").Lines, 8)
	_, err = w.Stat(ctx, "../")
	require.Error(t, err)
	dir, err := w.Mkdir(ctx, "/Projects/My  Notes")
	require.NoError(t, err)
	data := []byte("hello π")
	n, err := w.CreateFile(ctx, "Projects/my  notes/Σ.txt", data)
	require.NoError(t, err)
	require.Equal(t, dir.ID, n.ParentID)
	require.Equal(t, int64(len(data)), n.Size)
	require.Equal(t, time.UTC, n.CreatedAt.Location())
	_, err = w.Mkdir(ctx, "Projects/My  Notes/ς.TXT")
	require.ErrorAs(t, err, new(*fs.FileSystemError))
	_, err = w.CreateFile(ctx, "Projects/My  Notes/σ.txt", nil)
	require.Error(t, err)
	_, err = w.CreateFile(ctx, "empty", nil)
	require.NoError(t, err)
	_, err = w.ReadFile(ctx, "empty")
	require.NoError(t, err)
	_, err = w.ReadFile(ctx, "Projects")
	require.Error(t, err)
	_, err = w.List(ctx, "empty")
	require.Error(t, err)
	for _, path := range []string{"empty/sub", "missing/sub", "../bad", "CON", "Projects/.", "/"} {
		_, err = w.Mkdir(ctx, path)
		require.Error(t, err, path)
	}
	require.NoError(t, db.Close())
	again, err := Open(ctx, file)
	require.NoError(t, err)
	defer again.Close()
	w, err = Initialize(ctx, again)
	require.NoError(t, err)
	got, err := w.ReadFile(ctx, "projects/MY  NOTES/ς.txt")
	require.NoError(t, err)
	require.Equal(t, data, got)
	items, err := w.List(ctx, "Projects/My  Notes")
	require.NoError(t, err)
	require.Equal(t, []fs.Node{n}, items)
	_, err = again.Exec("CREATE TRIGGER fail BEFORE INSERT ON file_contents BEGIN SELECT RAISE(ABORT,'test'); END")
	require.NoError(t, err)
	_, err = w.CreateFile(ctx, "rollback", data)
	require.Error(t, err)
	_, err = w.Stat(ctx, "rollback")
	require.Error(t, err)
	_, err = again.Exec("PRAGMA user_version=99")
	require.NoError(t, err)
	_, err = Initialize(ctx, again)
	require.Error(t, err)
}
