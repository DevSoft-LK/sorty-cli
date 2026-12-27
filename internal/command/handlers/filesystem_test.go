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

func TestSortingPreview(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "preview.db"))
	require.NoError(t, err)
	defer db.Close()
	w, err := sqlite.Initialize(ctx, db)
	require.NoError(t, err)
	r := registry.New()
	require.NoError(t, handlers.RegisterFilesystem(r, w))
	d := dispatcher.New(r)
	run := func(input string) command.Result { return d.Execute(ctx, input) }
	before := run("ls Downloads")
	result := run("Sot downloads")
	require.Equal(t, "Sorting preview  /Downloads", result.Message)
	require.Equal(t, result, run("preview /Downloads"))
	require.Contains(t, result.Lines, "Documents/  (new)")
	require.Contains(t, result.Lines, "  Lecture Notes.pdf")
	require.Contains(t, result.Lines, "Ready 8   Conflicts 0   No changes made.")
	require.Equal(t, before, run("ls Downloads"))
	require.Equal(t, "/", run("pwd").Message)
	require.Contains(t, run("sot").Lines, "Nothing to sort.")
	run(`mkdir "My Files"`)
	run(`cd "My Files"`)
	run("mkdir images")
	run("touch images/CAT.png")
	run("touch Cat.PNG")
	run("touch dog.jpg")
	run("touch Documents")
	run("touch readme.txt")
	before = run("ls")
	nested := run("ls images")
	result = run("sot")
	require.Equal(t, result, run(`preview "/my files"`))
	require.Contains(t, result.Lines, "images/  (existing)")
	require.Contains(t, result.Lines, "  Cat.PNG  [conflict]")
	require.Contains(t, result.Lines, "  dog.jpg")
	require.Contains(t, result.Lines, "Documents/  (blocked by a file)")
	require.Contains(t, result.Lines, "  readme.txt  [conflict]")
	require.Contains(t, result.Lines, "Ready 2   Conflicts 2   No changes made.")
	require.Contains(t, result.Hint, "conflicts")
	require.Equal(t, before, run("ls"))
	require.Equal(t, nested, run("ls images"))
	for _, bad := range []string{"sot ../../", "preview missing", "sot dog.jpg", "sot a b"} {
		require.Equal(t, command.StatusError, run(bad).Status, bad)
	}
}

func TestConfirmVirtualSort(t *testing.T) {
	ctx := context.Background()
	filename := filepath.Join(t.TempDir(), "sort.db")
	db, err := sqlite.Open(ctx, filename)
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	w, err := sqlite.Initialize(ctx, db)
	require.NoError(t, err)
	shell := func() func(string) command.Result {
		r := registry.New()
		require.NoError(t, handlers.RegisterFilesystem(r, w))
		d := dispatcher.New(r)
		return func(input string) command.Result { return d.Execute(ctx, input) }
	}
	run := shell()
	const confirm = "organize --confirm"
	before := run("ls Downloads")
	require.Equal(t, command.StatusWarning, run(confirm).Status)
	require.Contains(t, run("sot downloads").Hint, confirm)
	require.Equal(t, command.StatusWarning, shell()(confirm).Status)
	require.Equal(t, command.StatusInfo, run("organize").Status)
	require.Equal(t, command.StatusWarning, run("organize --yes").Status)
	require.Equal(t, command.StatusCancelled, run("organize --cancel").Status)
	require.Equal(t, command.StatusWarning, run(confirm).Status)
	require.Equal(t, before, run("ls Downloads"))
	run("sot Downloads")
	run("cd Projects")
	require.Equal(t, command.StatusWarning, run(confirm).Status)
	run("sot")
	run("touch a.pdf")
	require.Equal(t, command.StatusWarning, run(confirm).Status)
	run("sot")
	run("touch b.png")
	require.Equal(t, command.StatusError, run(confirm).Status)
	run("mkdir images")
	before = run("ls")
	run("sot")
	// The second category now conflicts after Documents would have been created.
	run("touch images/B.PNG")
	require.Equal(t, command.StatusError, run(confirm).Status)
	require.Equal(t, before, run("ls"))
	require.Contains(t, run("ls images").Lines, "B.PNG  (0 B)")
	require.Contains(t, run("sot").Hint, "blocked")
	require.Equal(t, command.StatusWarning, run(confirm).Status)
	require.Equal(t, before, run("ls"))
	run("mkdir /Downloads/documents")
	const source = "/Downloads/Lecture Notes.pdf"
	const target = "/Downloads/documents/Lecture Notes.pdf"
	file, err := w.Stat(ctx, source)
	require.NoError(t, err)
	data, err := w.ReadFile(ctx, source)
	require.NoError(t, err)
	run("preview /downloads")
	sorted := run(confirm)
	require.Equal(t, command.StatusSuccess, sorted.Status)
	require.Contains(t, sorted.Hint, `ls "/Downloads"`)
	require.Equal(t, command.StatusWarning, run(confirm).Status)
	require.Equal(t, "/Projects", run("pwd").Message)
	require.Contains(t, run("ls /Downloads").Lines, "documents/")
	require.Equal(t, 0, run("det /Downloads").Details.Files)
	require.Equal(t, 5, run("det /Downloads").Details.Folders)
	require.NoError(t, db.Close())
	reopened, err := sqlite.Open(ctx, filename)
	require.NoError(t, err)
	defer reopened.Close()
	w, err = sqlite.Initialize(ctx, reopened)
	require.NoError(t, err)
	moved, err := w.Stat(ctx, target)
	require.NoError(t, err)
	require.Equal(t, file.ID, moved.ID)
	content, err := w.ReadFile(ctx, target)
	require.NoError(t, err)
	require.Equal(t, data, content)
	_, err = w.Stat(ctx, source)
	require.Error(t, err)
}

func TestFolderDetails(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "details.db"))
	require.NoError(t, err)
	defer db.Close()
	w, err := sqlite.Initialize(ctx, db)
	require.NoError(t, err)
	r := registry.New()
	require.NoError(t, handlers.RegisterFilesystem(r, w))
	d := dispatcher.New(r)
	run := func(input string) command.Result { return d.Execute(ctx, input) }
	before := run("ls Downloads")
	result := run("det downloads")
	require.Equal(t, "/Downloads", result.Message)
	require.NotNil(t, result.Details)
	require.Equal(t, "I can group these files into 5 categories.", result.Hint)
	require.Empty(t, result.Lines)
	require.Equal(t, 8, result.Details.Files)
	require.Equal(t, 5, len(result.Details.Groups))
	require.Equal(t, 3, result.Details.Groups[0].Count)
	require.Equal(t, "Documents", result.Details.Groups[0].Name)
	require.Equal(t, result, run("details /Downloads"))
	require.Equal(t, before, run("ls Downloads"))
	require.Equal(t, "/", run("pwd").Message)
	require.Equal(t, 4, run("det").Details.Folders)
	require.Equal(t, 0, run("det Projects").Details.Files)
	run("cd Projects")
	run("mkdir \"New Folder\"")
	run("touch \"New Folder/Photo.PNG\"")
	require.Equal(t, 0, run("det").Details.Files)
	require.Equal(t, "Images", run("det \"New Folder\"").Details.Groups[0].Name)
	for _, bad := range []string{"det /Downloads/Ideas.txt", "det /missing", "det ../../", "det a b"} {
		require.Equal(t, command.StatusError, run(bad).Status, bad)
	}
}
