package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

// resizeTestModel simulates a terminal resize event.
func resizeTestModel(
	t *testing.T,
	m Model,
	width int,
	height int,
) Model {
	t.Helper()

	updated, _ := m.Update(tea.WindowSizeMsg{
		Width:  width,
		Height: height,
	})

	model, ok := updated.(Model)
	require.True(t, ok)

	return model
}

func TestResizeUpdatesDimensions(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 120, 50)

	assert.Equal(t, 120, m.width)
	assert.Equal(t, 50, m.height)
}

func TestResizeUpdatesViewportWidth(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 100, 40)

	assert.Equal(t, 99, m.viewport.Width())
}

func TestResizeReservesInputSpace(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 80, 20)

	assert.LessOrEqual(
		t,
		m.viewport.Height(),
		19,
	)
}

func TestResizePreservesInputFocus(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 50, 20)

	assert.True(t, m.input.Focused())
}

func TestResizePreservesTypedInput(t *testing.T) {
	m := newReadyTestModel(t)

	m.input.SetValue("echo Hello Sorty")

	m = resizeTestModel(t, m, 45, 20)

	assert.Equal(
		t,
		"echo Hello Sorty",
		m.input.Value(),
	)
}

func TestResizePreservesOutput(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(
		t,
		m,
		"echo Persistent message",
	)

	original := m.output.Content()

	m = resizeTestModel(t, m, 45, 20)

	assert.Equal(t, original, m.output.Content())
}

func TestResizePreservesMultipleCommands(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo First")
	m, _ = executeTestCommand(t, m, "echo Second")
	m, _ = executeTestCommand(t, m, "echo Third")

	m = resizeTestModel(t, m, 50, 25)

	content := ansi.Strip(m.viewport.GetContent())

	assert.Contains(t, content, "First")
	assert.Contains(t, content, "Second")
	assert.Contains(t, content, "Third")
}

func TestResizeDoesNotDuplicateBanner(t *testing.T) {
	m := newReadyTestModel(t)

	widths := []int{
		100, 80, 65, 90, 120, 75, 100,
	}

	for _, width := range widths {
		m = resizeTestModel(t, m, width, 40)

		content := ansi.Strip(
			m.viewport.GetContent(),
		)

		assert.Equal(
			t,
			1,
			strings.Count(content, config.AppTagline),
			"Banner duplicated at width %d",
			width,
		)
	}
}

func TestResizeDoesNotDuplicateOutput(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	widths := []int{
		100, 50, 80, 45, 120, 60, 100,
	}

	for _, width := range widths {
		m = resizeTestModel(t, m, width, 40)

		content := ansi.Strip(
			m.viewport.GetContent(),
		)

		assert.Equal(
			t,
			1,
			strings.Count(
				content,
				"Available commands",
			),
			"Command output duplicated at width %d",
			width,
		)
	}
}

func TestResizeDoesNotModifyOutputBuffer(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")
	m, _ = executeTestCommand(t, m, "about")

	original := m.output.Content()

	for range 20 {
		m = resizeTestModel(t, m, 40, 15)
		m = resizeTestModel(t, m, 120, 50)
	}

	assert.Equal(t, original, m.output.Content())
}

func TestResizeFullBanner(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 100, 40)

	content := ansi.Strip(m.viewport.GetContent())

	assert.Contains(t, content, config.AppName)
	assert.Contains(t, content, config.AppTagline)
	assert.Contains(t, content, config.AppEdition)
}

func TestResizeCompactBanner(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 45, 30)

	content := ansi.Strip(m.viewport.GetContent())

	assert.Contains(t, content, config.AppName)
	assert.Contains(t, content, config.AppTagline)
	assert.NotContains(t, content, config.AppEdition)
}

func TestResizeMinimalBanner(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 25, 20)

	content := ansi.Strip(m.viewport.GetContent())

	assert.Contains(t, content, config.AppName)
	assert.NotContains(t, content, config.AppTagline)
	assert.NotContains(t, content, config.AppEdition)
}

func TestResizeRestoresFullBanner(t *testing.T) {
	m := newReadyTestModel(t)

	original := m.viewport.GetContent()

	m = resizeTestModel(t, m, 25, 15)
	m = resizeTestModel(t, m, 45, 25)
	m = resizeTestModel(t, m, 100, 40)

	assert.Equal(
		t,
		original,
		m.viewport.GetContent(),
	)
}

func TestResizeWordWrapping(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	m = resizeTestModel(t, m, 40, 40)

	content := ansi.Strip(m.viewport.GetContent())

	normalized := strings.Join(
		strings.Fields(content),
		" ",
	)

	assert.Contains(
		t,
		normalized,
		"Display information about Sorty",
	)

	assert.Contains(
		t,
		normalized,
		"Display the current local date and time",
	)

	assert.Contains(
		t,
		normalized,
		"Display Sorty version information",
	)
}

func TestResizeOutputFitsViewport(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	widths := []int{
		30, 40, 50, 60, 80, 100,
	}

	for _, width := range widths {
		m = resizeTestModel(t, m, width, 40)

		lines := strings.Split(
			m.viewport.GetContent(),
			"\n",
		)

		for _, line := range lines {
			assert.LessOrEqual(
				t,
				lipgloss.Width(line),
				m.viewport.Width(),
				"Line exceeds viewport width %d: %q",
				m.viewport.Width(),
				line,
			)
		}
	}
}

func TestResizeRestoresOriginalWrapping(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	original := m.viewport.GetContent()

	m = resizeTestModel(t, m, 35, 20)
	m = resizeTestModel(t, m, 100, 40)

	assert.Equal(
		t,
		original,
		m.viewport.GetContent(),
	)
}

func TestResizeAfterClear(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo OldMessage")
	m, _ = executeTestCommand(t, m, "clear")

	m = resizeTestModel(t, m, 80, 30)

	content := ansi.Strip(m.viewport.GetContent())

	assert.NotContains(t, content, "OldMessage")
	assert.Contains(t, content, config.AppName)
	assert.True(t, m.output.IsEmpty())
}

func TestResizeAfterCLS(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo OldMessage")
	m, _ = executeTestCommand(t, m, "cls")

	m = resizeTestModel(t, m, 80, 30)

	content := ansi.Strip(m.viewport.GetContent())

	assert.NotContains(t, content, "OldMessage")
	assert.Contains(t, content, config.AppName)
	assert.True(t, m.output.IsEmpty())
}

func TestResizeAllowsCommandExecution(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 45, 20)

	m, _ = executeTestCommand(
		t,
		m,
		"echo Working",
	)

	assert.Contains(
		t,
		m.output.Content(),
		"Working",
	)

	assert.True(t, m.input.Focused())
	assert.False(t, m.quitting)
}

func TestResizeZeroDimensions(t *testing.T) {
	m := newReadyTestModel(t)

	require.NotPanics(t, func() {
		m = resizeTestModel(t, m, 0, 0)
		m.View()
	})

	assert.GreaterOrEqual(t, m.viewport.Width(), 1)
	assert.GreaterOrEqual(t, m.viewport.Height(), 1)
}

func TestResizeSingleCell(t *testing.T) {
	m := newReadyTestModel(t)

	require.NotPanics(t, func() {
		m = resizeTestModel(t, m, 1, 1)
		m.View()
	})

	assert.Equal(t, 1, m.viewport.Width())
	assert.Equal(t, 1, m.viewport.Height())
}

func TestResizeLargeTerminal(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 300, 150)

	assert.Equal(t, 300, m.width)
	assert.Equal(t, 150, m.height)
	assert.Equal(t, 299, m.viewport.Width())
	assert.True(t, m.ready)
}

func TestResizeRepeatedly(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	original := m.output.Content()

	assert.NotPanics(t, func() {
		for i := range 100 {
			width := 30 + i%100
			height := 10 + i%40

			m = resizeTestModel(
				t,
				m,
				width,
				height,
			)
		}
	})

	assert.Equal(t, original, m.output.Content())
	assert.True(t, m.input.Focused())
	assert.True(t, m.ready)
	assert.False(t, m.quitting)
}

func TestResizeKeepsViewportAtBottom(t *testing.T) {
	m := newReadyTestModel(t)

	for range 10 {
		m, _ = executeTestCommand(t, m, "help")
	}

	m = resizeTestModel(t, m, 60, 15)

	assert.True(t, m.viewport.AtBottom())
}
