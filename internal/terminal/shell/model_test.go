package shell

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

// newTestModel creates a shell with registered commands.
func newTestModel(t *testing.T) Model {
	t.Helper()

	r := registry.New()

	err := handlers.RegisterBuiltins(r)
	require.NoError(t, err)

	d := dispatcher.New(r)

	return NewModel(d)
}

// newReadyTestModel simulates terminal initialization.
func newReadyTestModel(t *testing.T) Model {
	t.Helper()

	m := newTestModel(t)

	updated, _ := m.Update(tea.WindowSizeMsg{
		Width:  100,
		Height: 40,
	})

	model, ok := updated.(Model)
	require.True(t, ok)

	return model
}

// executeTestCommand simulates submitting user input.
func executeTestCommand(
	t *testing.T,
	m Model,
	input string,
) (Model, tea.Cmd) {
	t.Helper()

	m.input.SetValue(input)

	updated, cmd := m.Update(tea.KeyPressMsg{
		Code: tea.KeyEnter,
	})

	model, ok := updated.(Model)
	require.True(t, ok)

	return model, cmd
}

func TestNewModel(t *testing.T) {
	m := newTestModel(t)

	assert.NotNil(t, m.dispatcher)
	assert.NotNil(t, m.output)
	assert.False(t, m.ready)
	assert.False(t, m.quitting)
	assert.True(t, m.output.IsEmpty())
}

func TestModelInputFocused(t *testing.T) {
	m := newTestModel(t)

	assert.True(t, m.input.Focused())
}

func TestModelInputPlaceholder(t *testing.T) {
	m := newTestModel(t)

	assert.Equal(
		t,
		"Enter a command...",
		m.input.Placeholder,
	)
}

func TestModelInputCharacterLimit(t *testing.T) {
	m := newTestModel(t)

	assert.Equal(t, 256, m.input.CharLimit)
}

func TestModelInitialInputEmpty(t *testing.T) {
	m := newTestModel(t)

	assert.Empty(t, m.input.Value())
}

func TestModelInitReturnsCommand(t *testing.T) {
	m := newTestModel(t)

	assert.NotNil(t, m.Init())
}

func TestModelInitializingView(t *testing.T) {
	m := newTestModel(t)

	view := m.View()

	assert.Contains(
		t,
		view.Content,
		"Initializing Sorty...",
	)
}

func TestModelBecomesReady(t *testing.T) {
	m := newReadyTestModel(t)

	assert.True(t, m.ready)
	assert.Equal(t, 100, m.width)
	assert.Equal(t, 40, m.height)
}

func TestModelAlternateScreen(t *testing.T) {
	m := newReadyTestModel(t)

	view := m.View()

	assert.True(t, view.AltScreen)
}

func TestModelWindowTitle(t *testing.T) {
	m := newReadyTestModel(t)

	view := m.View()

	assert.Equal(t, "Sorty CLI", view.WindowTitle)
}

func TestModelEmptyCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, cmd := executeTestCommand(t, m, "")

	assert.Nil(t, cmd)
	assert.True(t, m.output.IsEmpty())
	assert.False(t, m.quitting)
}

func TestModelWhitespaceCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, cmd := executeTestCommand(t, m, "    ")

	assert.Nil(t, cmd)
	assert.True(t, m.output.IsEmpty())
	assert.False(t, m.quitting)
}

func TestModelEchoCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(
		t,
		m,
		"echo Hello Sorty",
	)

	assert.Contains(
		t,
		m.output.Content(),
		"Hello Sorty",
	)

	assert.Empty(t, m.input.Value())
}

func TestModelHelpCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	assert.Contains(
		t,
		m.output.Content(),
		"Available commands",
	)
}

func TestModelUnknownCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(
		t,
		m,
		"invalidcommand",
	)

	assert.Contains(
		t,
		m.output.Content(),
		"Unknown command",
	)

	assert.False(t, m.quitting)
}

func TestModelClearCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo Previous")
	m, _ = executeTestCommand(t, m, "clear")

	assert.True(t, m.output.IsEmpty())

	assert.NotContains(
		t,
		m.viewport.GetContent(),
		"Previous",
	)

	assert.Contains(
		t,
		m.viewport.GetContent(),
		"Everything in its place.",
	)
}

func TestModelCLSCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo Previous")
	m, _ = executeTestCommand(t, m, "cls")

	assert.True(t, m.output.IsEmpty())

	assert.Contains(
		t,
		m.viewport.GetContent(),
		"Everything in its place.",
	)
}

func TestModelRepeatedClear(t *testing.T) {
	m := newReadyTestModel(t)

	for range 5 {
		m, _ = executeTestCommand(t, m, "clear")
	}

	assert.True(t, m.output.IsEmpty())
	assert.True(t, m.input.Focused())
	assert.False(t, m.quitting)
}

func TestModelInputAfterClear(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "clear")
	m, _ = executeTestCommand(t, m, "echo Working")

	assert.Contains(
		t,
		m.output.Content(),
		"Working",
	)
}

func TestModelExitCommand(t *testing.T) {
	m := newReadyTestModel(t)

	m, cmd := executeTestCommand(t, m, "exit")

	assert.True(t, m.quitting)
	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, cmd())
}

func TestModelCtrlC(t *testing.T) {
	m := newReadyTestModel(t)

	updated, cmd := m.Update(tea.KeyPressMsg{
		Code: 'c',
		Mod:  tea.ModCtrl,
	})

	model, ok := updated.(Model)
	require.True(t, ok)

	assert.True(t, model.quitting)
	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, cmd())
}

func TestModelGoodbyeView(t *testing.T) {
	m := newReadyTestModel(t)

	m.quitting = true

	assert.Contains(
		t,
		m.View().Content,
		"Goodbye from Sorty.",
	)
}
