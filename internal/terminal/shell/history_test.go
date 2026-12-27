package shell

import (
	"strconv"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestHistoryNavigation(t *testing.T) {
	m := newReadyTestModel(t)
	press := func(code rune) {
		next, _ := m.Update(tea.KeyPressMsg{Code: code})
		m = next.(Model)
	}
	press(tea.KeyUp)
	require.Empty(t, m.input.Value())
	const first = `echo "Hello  世界"`
	m, _ = executeTestCommand(t, m, first)
	m, _ = executeTestCommand(t, m, "unknown")
	m, _ = executeTestCommand(t, m, "   ")
	before := m.output.Content()
	m.input.SetValue("echo draft")
	m.input.SetCursor(3)
	press(tea.KeyUp)
	require.Equal(t, "unknown", m.input.Value())
	press(tea.KeyUp)
	press(tea.KeyUp)
	require.Equal(t, first, m.input.Value())
	require.Equal(t, len([]rune(first)), m.input.Position())
	press(tea.KeyDown)
	press(tea.KeyDown)
	press(tea.KeyDown)
	require.Equal(t, "echo draft", m.input.Value())
	require.Equal(t, 3, m.input.Position())
	require.True(t, m.input.Focused())
	require.Equal(t, before, m.output.Content())
	press(tea.KeyUp)
	press(tea.KeyBackspace)
	press(tea.KeyEnter)
	require.Equal(t, []string{first, "unknown", "unknow"}, m.history.entries)
}

func TestHistoryListingAndClear(t *testing.T) {
	m := newReadyTestModel(t)
	m, _ = executeTestCommand(t, m, "history")
	require.Contains(t, m.output.Content(), "No previous commands")
	m, _ = executeTestCommand(t, m, "echo hi")
	m, _ = executeTestCommand(t, m, "cls")
	require.True(t, m.output.IsEmpty())
	m, _ = executeTestCommand(t, m, "hist")
	require.Contains(t, ansi.Strip(m.output.Content()), "  1  history\n  2  echo hi\n  3  cls")
	require.NotContains(t, m.output.Content(), "  4  hist")
	require.Empty(t, newReadyTestModel(t).history.entries)
}

func TestHistoryLimit(t *testing.T) {
	var h commandHistory
	for i := 0; i <= historyLimit; i++ {
		h.record(strconv.Itoa(i))
	}
	require.Len(t, h.entries, historyLimit)
	require.Equal(t, "1", h.entries[0])
	require.Equal(t, strconv.Itoa(historyLimit), h.entries[historyLimit-1])
}
