package shell

import (
	"context"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/storage/sqlite"
	"github.com/stretchr/testify/require"
)

func TestTabCycle(t *testing.T) {
	m := newReadyTestModel(t)
	m.input.SetValue("cl")
	m.input.CursorEnd()
	for _, want := range []string{"clear ", "cls ", "clear "} {
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		m = next.(Model)
		require.Equal(t, want, m.input.Value())
		require.True(t, m.input.Focused())
		require.Empty(t, m.history.entries)
		require.True(t, m.output.IsEmpty())
	}
	m, _ = executeTestCommand(t, m, "echo ok")
	m.input.SetValue("he")
	m.input.CursorEnd()
	for _, key := range []rune{tea.KeyTab, tea.KeyUp, tea.KeyDown} {
		next, _ := m.Update(tea.KeyPressMsg{Code: key})
		m = next.(Model)
	}
	require.Equal(t, "help ", m.input.Value())
}

func TestVirtualPathCompletion(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "tab.db"))
	require.NoError(t, err)
	defer db.Close()
	w, err := sqlite.Initialize(ctx, db)
	require.NoError(t, err)
	r := registry.New()
	require.NoError(t, handlers.RegisterBuiltins(r))
	require.NoError(t, handlers.RegisterFilesystem(r, w))
	d := dispatcher.New(r)
	d.Execute(ctx, `mkdir "Projects/My  Work"`)
	d.Execute(ctx, `touch "Projects/My  Work/世界.txt"`)
	d.Execute(ctx, "cd Projects")
	for input, want := range map[string]string{
		"CA":                          "cat ",
		"help pre":                    "help preview",
		"? dow":                       "? download",
		"cd my":                       `cd "My  Work/"`,
		"preview ../dow":              "preview ../Downloads/",
		"details /pR":                 "details /Projects/",
		"cat /Downloads/lec":          `cat "/Downloads/Lecture Notes.pdf"`,
		`cat "My  Work/世`:             `cat "My  Work/世界.txt"`,
		"cat '../Downloads/Lecture N": `cat "../Downloads/Lecture Notes.pdf"`,
	} {
		got := d.Complete(ctx, input, len([]rune(input)))
		require.Len(t, got, 1, input)
		require.Equal(t, want, got[0].Text)
		if input == "cd my" {
			require.Equal(t, len(want)-1, got[0].Cursor)
		}
	}
	for _, input := range []string{"cd ../Downloads/Beach", "cat ../../Dow", "cat missing/a", "download /Do", "echo /Do", "cat a b", "cat C:/"} {
		require.Empty(t, d.Complete(ctx, input, len(input)), input)
	}
	require.Equal(t, "cat /Downloads", d.Complete(ctx, "ca /Downloads", 2)[0].Text)
	require.Equal(t, "/Projects", d.Execute(ctx, "pwd").Message)
}
