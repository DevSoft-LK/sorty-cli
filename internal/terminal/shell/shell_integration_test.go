package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

func TestIntegrationStartup(t *testing.T) {
	m := newReadyTestModel(t)

	content := ansi.Strip(m.View().Content)

	assert.Contains(t, content, config.AppName)
	assert.Contains(t, content, config.AppTagline)
	assert.Contains(t, content, "Ask Moxy AI > ")
	assert.NotContains(t, content, "[virtual]")
	assert.Contains(t, content, "Enter a command...")
	assert.True(t, m.input.Focused())
}

func TestIntegrationMultipleCommands(t *testing.T) {
	m := newReadyTestModel(t)

	commands := []string{
		"help",
		"about",
		"version",
		"echo Hello Sorty",
	}

	for _, input := range commands {
		m, _ = executeTestCommand(t, m, input)
	}

	content := ansi.Strip(m.output.Content())

	assert.Contains(t, content, "Available commands")
	assert.Contains(t, content, config.AppName)
	assert.Contains(t, content, config.AppVersion)
	assert.Contains(t, content, "Hello Sorty")
	assert.False(t, m.quitting)
}

func TestIntegrationCommandOrder(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo FIRST")
	m, _ = executeTestCommand(t, m, "echo SECOND")
	m, _ = executeTestCommand(t, m, "echo THIRD")

	content := ansi.Strip(m.output.Content())

	first := strings.Index(content, "FIRST")
	second := strings.Index(content, "SECOND")
	third := strings.Index(content, "THIRD")

	require.NotEqual(t, -1, first)
	require.NotEqual(t, -1, second)
	require.NotEqual(t, -1, third)

	assert.Less(t, first, second)
	assert.Less(t, second, third)
}

func TestIntegrationUnknownCommandRecovery(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(
		t,
		m,
		"invalidcommand",
	)

	m, _ = executeTestCommand(
		t,
		m,
		"echo Recovered",
	)

	content := ansi.Strip(m.output.Content())

	assert.Contains(t, content, "Unknown command")
	assert.Contains(t, content, "Recovered")
	assert.True(t, m.input.Focused())
	assert.False(t, m.quitting)
}

func TestIntegrationClearWorkflow(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")
	m, _ = executeTestCommand(t, m, "echo Previous")
	m, _ = executeTestCommand(t, m, "clear")

	content := ansi.Strip(m.View().Content)

	assert.NotContains(t, content, "Previous")
	assert.NotContains(t, content, "Available commands")
	assert.Contains(t, content, config.AppName)
	assert.Contains(t, content, config.AppTagline)
	assert.True(t, m.output.IsEmpty())

	m, _ = executeTestCommand(t, m, "echo NewMessage")

	assert.Contains(t, m.output.Content(), "NewMessage")
}

func TestIntegrationClearAndCLSEquivalence(t *testing.T) {
	first := newReadyTestModel(t)
	second := newReadyTestModel(t)

	first, _ = executeTestCommand(t, first, "help")
	second, _ = executeTestCommand(t, second, "help")

	first, _ = executeTestCommand(t, first, "clear")
	second, _ = executeTestCommand(t, second, "cls")

	assert.Equal(
		t,
		first.viewport.GetContent(),
		second.viewport.GetContent(),
	)

	assert.Equal(
		t,
		first.output.Content(),
		second.output.Content(),
	)
}

func TestIntegrationRepeatedCommands(t *testing.T) {
	m := newReadyTestModel(t)

	for range 10 {
		m, _ = executeTestCommand(t, m, "help")
	}

	content := ansi.Strip(m.output.Content())

	assert.Equal(
		t,
		10,
		strings.Count(content, "Available commands"),
	)
}

func TestIntegrationEmptyInputPreservesOutput(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")

	original := m.output.Content()

	m, _ = executeTestCommand(t, m, "")
	m, _ = executeTestCommand(t, m, "   ")

	assert.Equal(t, original, m.output.Content())
	assert.True(t, m.input.Focused())
}

func TestIntegrationInputResetAfterCommands(t *testing.T) {
	m := newReadyTestModel(t)

	commands := []string{
		"help",
		"version",
		"about",
		"unknowncommand",
		"clear",
		"cls",
	}

	for _, input := range commands {
		m, _ = executeTestCommand(t, m, input)

		assert.Empty(
			t,
			m.input.Value(),
			"Input was not reset after %s",
			input,
		)

		assert.True(t, m.input.Focused())
	}
}

func TestIntegrationHelpCommandDetails(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help about")

	content := ansi.Strip(m.output.Content())

	assert.Contains(t, content, "Usage: about")
	assert.Contains(t, content, "Category:")
	assert.Contains(t, content, "Sorty")
}

func TestIntegrationUnicodeInput(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(
		t,
		m,
		"echo ආයුබෝවන්",
	)

	content := ansi.Strip(m.output.Content())

	assert.Equal(
		t,
		2,
		strings.Count(content, "ආයුබෝවන්"),
	)
}

func TestIntegrationResizeDuringSession(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo FirstMessage")

	m = resizeTestModel(t, m, 45, 20)

	m, _ = executeTestCommand(t, m, "echo SecondMessage")

	m = resizeTestModel(t, m, 120, 50)

	content := ansi.Strip(m.viewport.GetContent())

	assert.Contains(t, content, "FirstMessage")
	assert.Contains(t, content, "SecondMessage")
	assert.True(t, m.input.Focused())
}

func TestIntegrationClearAfterResize(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "echo OldContent")

	m = resizeTestModel(t, m, 45, 20)

	m, _ = executeTestCommand(t, m, "clear")

	m = resizeTestModel(t, m, 100, 40)

	content := ansi.Strip(m.viewport.GetContent())

	assert.NotContains(t, content, "OldContent")
	assert.Contains(t, content, config.AppTagline)
	assert.True(t, m.output.IsEmpty())
}

func TestIntegrationPageUpAndPageDown(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 80, 15)

	for range 10 {
		m, _ = executeTestCommand(t, m, "help")
	}

	require.True(t, m.viewport.AtBottom())

	originalOffset := m.viewport.YOffset()

	updated, _ := m.Update(tea.KeyPressMsg{
		Code: tea.KeyPgUp,
	})

	m = updated.(Model)

	assert.Less(
		t,
		m.viewport.YOffset(),
		originalOffset,
	)

	updated, _ = m.Update(tea.KeyPressMsg{
		Code: tea.KeyPgDown,
	})

	m = updated.(Model)

	assert.True(t, m.viewport.AtBottom())
}

func TestIntegrationCommandAfterScrolling(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 80, 15)

	for range 10 {
		m, _ = executeTestCommand(t, m, "help")
	}

	m.viewport.GotoTop()

	require.True(t, m.viewport.AtTop())
	require.False(t, m.viewport.AtBottom())

	m, _ = executeTestCommand(
		t,
		m,
		"echo LatestMessage",
	)

	assert.True(t, m.viewport.AtBottom())

	assert.Contains(
		t,
		ansi.Strip(m.View().Content),
		"LatestMessage",
	)
}

func TestIntegrationClearAfterScrolling(t *testing.T) {
	m := newReadyTestModel(t)

	m = resizeTestModel(t, m, 80, 20)

	for range 10 {
		m, _ = executeTestCommand(t, m, "help")
	}

	m.viewport.GotoTop()

	m, _ = executeTestCommand(t, m, "clear")

	assert.True(t, m.output.IsEmpty())
	assert.True(t, m.viewport.AtTop())
	assert.True(t, m.input.Focused())
}

func TestIntegrationRepeatedClearCycles(t *testing.T) {
	m := newReadyTestModel(t)

	for range 20 {
		m, _ = executeTestCommand(t, m, "help")
		m, _ = executeTestCommand(t, m, "clear")

		assert.True(t, m.output.IsEmpty())
		assert.True(t, m.input.Focused())
		assert.False(t, m.quitting)
	}
}

func TestIntegrationSessionExit(t *testing.T) {
	m := newReadyTestModel(t)

	m, _ = executeTestCommand(t, m, "help")
	m, _ = executeTestCommand(t, m, "about")

	m, cmd := executeTestCommand(t, m, "exit")

	assert.True(t, m.quitting)

	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, cmd())

	assert.Contains(
		t,
		ansi.Strip(m.View().Content),
		"Goodbye from Sorty.",
	)
}

func TestIntegrationCompleteSession(t *testing.T) {
	m := newReadyTestModel(t)

	// Explore available commands.
	m, _ = executeTestCommand(t, m, "help")
	m, _ = executeTestCommand(t, m, "about")
	m, _ = executeTestCommand(t, m, "version")

	// Resize the terminal.
	m = resizeTestModel(t, m, 45, 20)

	// Recover from an invalid command.
	m, _ = executeTestCommand(t, m, "wrongcommand")
	m, _ = executeTestCommand(t, m, "echo Working")

	assert.Contains(t, m.output.Content(), "Working")

	// Clear the terminal.
	m, _ = executeTestCommand(t, m, "cls")

	assert.True(t, m.output.IsEmpty())

	// Restore the original terminal size.
	m = resizeTestModel(t, m, 100, 40)

	// Continue the session.
	m, _ = executeTestCommand(t, m, "echo FinalMessage")

	content := ansi.Strip(m.viewport.GetContent())

	assert.Contains(t, content, "FinalMessage")
	assert.NotContains(t, content, "wrongcommand")
	assert.NotContains(t, content, config.AppTagline)

	// Exit the application.
	m, cmd := executeTestCommand(t, m, "exit")

	assert.True(t, m.quitting)
	assert.NotNil(t, cmd)
}

func TestCompanionBelowHistory(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("SORTY_REDUCE_MOTION", "")
	w := newWelcomeModel(resizeTestModel(t, newReadyTestModel(t), 90, 24))
	send := func(msg tea.Msg) { next, _ := w.Update(msg); w = next.(welcomeModel) }
	run := func(cmd string) {
		m := w.Model.(Model)
		m.input.SetValue(cmd)
		w.Model = m
		send(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	run("about")
	require.Equal(t, moxyThumb, w.moxy.pose())
	run("orgnize")
	m := w.Model.(Model)
	require.Equal(t, "?", m.reaction)
	require.Contains(t, m.companion(moxyRest), marks["?"][0])
	require.NotEqual(t, m.companion(moxyRest), m.companion(moxyBob))
	require.Equal(t, strings.Count(m.companion(moxyBob), "\n"), 12)
	require.NotContains(t, m.viewport.GetContent(), m.companion(moxyRest))
	for range 4 {
		run("help")
	}
	for _, code := range []rune{tea.KeyPgUp, tea.KeyPgDown} {
		send(tea.KeyPressMsg{Code: code})
		m = w.Model.(Model)
		require.NotEmpty(t, w.moxy.frames)
		v := w.View().Content
		require.Equal(t, m.viewport.View()+"\n"+m.companion(w.moxy.pose())+m.input.View(), v)
		require.LessOrEqual(t, strings.Count(v, "\n")+1, 24)
		require.True(t, m.input.Focused())
	}
	send(tea.WindowSizeMsg{Width: 40, Height: 10})
	require.Equal(t, 1, w.Model.(Model).companionRows())
	run("cls")
	require.Zero(t, w.Model.(Model).companionRows())
	require.Contains(t, ansi.Strip(w.View().Content), config.AppTagline)
}

func TestHiWaves(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("SORTY_REDUCE_MOTION", "")
	for _, name := range []string{"hi", "Hi", "HI"} {
		m := resizeTestModel(t, newReadyTestModel(t), 90, 24)
		m.input.SetValue(name)
		next, _ := newWelcomeModel(m).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		w := next.(welcomeModel)
		require.Contains(t, ansi.Strip(w.View().Content), "Hi! I am Moxy AI.")
		require.Equal(t, moxyGreeting[:], w.moxy.frames)
		m, _ = executeTestCommand(t, w.Model.(Model), "hi extra")
		require.Equal(t, "!", m.reaction)
		require.False(t, m.greeting)
	}
}
