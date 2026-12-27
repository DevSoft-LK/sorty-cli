package shell

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/storage/sqlite"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestMozKitOverview(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "mozkit.db"))
	require.NoError(t, err)
	defer db.Close()
	store, err := sqlite.Initialize(ctx, db)
	require.NoError(t, err)
	r := registry.New()
	require.NoError(t, handlers.RegisterBuiltins(r))
	require.NoError(t, handlers.RegisterFilesystem(r, store))
	d := dispatcher.New(r)
	run := func(input string) command.Result { return d.Execute(ctx, input) }
	require.Equal(t, command.StatusError, run("mozkit extra").Status)
	require.Contains(t, renderResult(run("help mozkit")), "Usage: mozkit")
	require.Contains(t, renderResult(run("mozkit")), "sot /Downloads")
	require.Equal(t, command.StatusWarning, run("organize --confirm").Status)
	run("mkdir /Downloads/documents")
	before := run("ls Downloads")
	run("sot Downloads")
	result := run("mozkit")
	require.Equal(t, result, run("mozkit"))
	require.Equal(t, before, run("ls Downloads"))
	t.Setenv("NO_COLOR", "1")
	plain := renderResult(result)
	require.Equal(t, plain, ansi.Strip(plain))
	require.Contains(t, plain, "Mozilla Campus Club of SLIIT")
	require.Equal(t, 4, strings.Count(plain, "CREATE"))
	require.Equal(t, 8, strings.Count(plain, "MOVE"))
	require.Contains(t, plain, "Lecture Notes.pdf -> documents/Lecture Notes.pdf")
	t.Setenv("NO_COLOR", "")
	require.Equal(t, plain, ansi.Strip(renderResult(result)))
	require.Equal(t, command.StatusSuccess, run("organize --confirm").Status)
	require.Contains(t, renderResult(run("mozkit")), "No pending sort")
	require.Equal(t, command.StatusSuccess, run("undo").Status)
	require.Equal(t, before, run("ls Downloads"))
}
