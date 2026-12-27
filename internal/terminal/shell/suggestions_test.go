package shell

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/stretchr/testify/require"
)

func TestMoxySuggestions(t *testing.T) {
	r := registry.New()
	require.NoError(t, handlers.RegisterBuiltins(r))
	// No workspace is needed: even a suggested confirmation must not run.
	require.NoError(t, handlers.RegisterFilesystem(r, nil))
	d := dispatcher.New(r)
	run := func(line string) command.Result { return d.Execute(context.Background(), line) }
	for input, want := range map[string]string{
		"orgnize --confirm":  "organize --confirm",
		"HElp downlaod":      "help download",
		"sl":                 "ls",
		"hsit":               "hist",
		"preveiw Downloads":  "preview Downloads",
		"doownlaod test.txt": "download test.txt",
	} {
		result := run(input)
		require.Equal(t, command.ErrUnknownCommand, result.Code, input)
		require.Equal(t, want, result.Correction, input)
		require.Contains(t, result.Hint, "Did you mean")
	}
	require.Empty(t, run("zzzzzzz").Correction)
	require.Empty(t, run("hi").Correction)
	require.Empty(t, run("moxyai organize --confirm").Correction)
	require.Contains(t, run("moxyai how do I sort files?").Hint, "sot /Downloads")
	require.Contains(t, run("moxyai orgnize").Hint, "organize")
	require.Contains(t, run("moxyai undo").Hint, "Restore")
	require.Contains(t, run("mkdir").Hint, "help mkdir")
	tie := run("dat")
	require.Contains(t, tie.Hint, "cat")
	require.Contains(t, tie.Hint, "date")
	require.Empty(t, tie.Correction)
}

func TestMoxyTabCorrection(t *testing.T) {
	m := newReadyTestModel(t)
	const typo = `  ehco   "hello  世界"`
	m, _ = executeTestCommand(t, m, typo)
	require.Contains(t, m.hint, "Tab")
	before := m.output.Content()
	press := func(key rune) {
		next, _ := m.Update(tea.KeyPressMsg{Code: key})
		m = next.(Model)
	}
	press(tea.KeyTab)
	require.Equal(t, `  echo   "hello  世界"`, m.input.Value())
	require.Equal(t, before, m.output.Content())
	require.Equal(t, []string{typo}, m.history.entries)
	require.Empty(t, m.hint)
	press(tea.KeyEnter)
	require.Len(t, m.history.entries, 2)
	m, _ = executeTestCommand(t, m, "hlep")
	press(tea.KeyEsc)
	require.Empty(t, m.correction)
	m.input.SetValue("hlep")
	m.input.CursorEnd()
	press(tea.KeyTab)
	require.Equal(t, "help ", m.input.Value())
}
