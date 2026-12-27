package shell

import (
	"charm.land/lipgloss/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/organization"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestDetailsBars(t *testing.T) {
	r := command.Result{Message: "/Downloads", Details: &organization.Details{Files: 8, Folders: 1, Bytes: 345, Groups: []organization.Group{{Name: "Images", Count: 2}, {Name: "Documents", Count: 6}}}}
	output := ansi.Strip(renderResult(r))
	require.Contains(t, output, "Files 8   Folders 1   Size 345 B")
	require.Contains(t, output, "∼∼∼─────────")
	require.Contains(t, output, "∼∼∼∼∼∼∼∼∼───")
	require.Contains(t, output, "25.0%")
	require.Contains(t, output, "75.0%")
}

func TestDetailsLiveHint(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	const hint = "I can group these files into 5 categories."
	r := command.Result{Message: "/Downloads", Hint: hint, Details: &organization.Details{Files: 8, Groups: []organization.Group{{Name: "Documents", Count: 3}, {Name: "Images", Count: 2}}}}
	out := ansi.Strip(renderResult(r))
	require.NotContains(t, out, hint)
	require.Contains(t, out, "/Downloads\n\nFiles 8   Folders 0   Size 0 B\n\nDocuments  ∼∼∼∼∼───────   3  37.5%\n\nImages")
	m := newReadyTestModel(t)
	m.output.Append(out)
	m.hint = hint
	for _, width := range []int{100, 49, 41, 25} {
		m = resizeTestModel(t, m, width, 32)
		block := m.companion(moxyRest)
		require.Equal(t, m.companionRows(), strings.Count(block, "\n"))
		require.LessOrEqual(t, lipgloss.Width(block), width-1)
		require.Contains(t, ansi.Strip(block), "Moxy AI")
		if width == 100 {
			require.Contains(t, ansi.Strip(block), hint)
		}
		require.NotContains(t, m.viewport.GetContent(), hint)
	}
	m = resizeTestModel(t, m, 80, 24)
	require.Equal(t, 8, m.companionRows())
	require.Contains(t, ansi.Strip(m.companion(moxyRest)), hint)
	require.NotEqual(t, m.companion(moxyRest), m.companion(moxyBlink))
	m, _ = executeTestCommand(t, m, "about")
	require.Empty(t, m.hint)
}
