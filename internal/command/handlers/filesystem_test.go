package handlers_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/storage/sqlite"
	"github.com/stretchr/testify/require"
)

func TestVirtualSession(t *testing.T) {
	ctx := context.Background()
	filename := filepath.Join(t.TempDir(), "workspace.db")
	open := func() (*sqlite.Workspace, func()) {
		db, err := sqlite.Open(ctx, filename)
		require.NoError(t, err)
		closeDB := func() { require.NoError(t, db.Close()) }
		t.Cleanup(closeDB)
		w, err := sqlite.Initialize(ctx, db)
		require.NoError(t, err)
		return w, closeDB
	}
	shell := func(w *sqlite.Workspace) func(string) command.Result {
		r := registry.New()
		require.NoError(t, handlers.RegisterFilesystem(r, w))
		d := dispatcher.New(r)
		return func(input string) command.Result { return d.Execute(ctx, input) }
	}
	w, closeDB := open()
	run := shell(w)
	require.Equal(t, "/", run("pwd").Message)
	require.Equal(t, "/Projects", run("cd projects").Message)
	require.Equal(t, command.StatusSuccess, run("mkdir \"My  Notes\"").Status)
	require.Equal(t, "/Projects/My  Notes", run("cd \"my  notes\"").Message)
	require.Equal(t, command.StatusSuccess, run("touch Draft.txt").Status)
	require.Contains(t, run("ls").Lines, "Draft.txt  (0 B)")
	require.Equal(t, command.Info(""), run("cat draft.TXT"))
	require.Contains(t, run("cat \"/Downloads/Lecture Notes.pdf\"").Message, "Lecture Notes.pdf")
	for _, bad := range []string{"cd Draft.txt", "cd missing", "cd ../../..", "mkdir ..", "touch .", "mkdir NUL", "touch DRAFT.TXT", "mkdir draft.txt", "cat .", "pwd extra", "touch", "cd", "mkdir missing/sub", "cat C:/Windows/system.ini"} {
		require.Equal(t, command.StatusError, run(bad).Status, bad)
		require.Equal(t, "/Projects/My  Notes", run("pwd").Message)
	}
	require.Equal(t, "/", shell(w)("pwd").Message)
	require.Equal(t, "/Projects", run("cd ..").Message)
	require.Equal(t, "/", run("cd /").Message)
	_, err := w.CreateFile(ctx, "test.txt", []byte("one\r\ntwo\x1b[2J"))
	require.NoError(t, err)
	require.NotContains(t, run("cat test.txt").Message, "\x1b")
	closeDB()
	reopened, _ := open()
	run = shell(reopened)
	require.Contains(t, run("ls \"projects/My  Notes\"").Lines, "Draft.txt  (0 B)")
}
