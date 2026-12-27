package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

func TestWelcomePromptAfterClear(t *testing.T) {
	m := newReadyTestModel(t)
	for _, command := range []string{"clear", "cls"} {
		m, _ = executeTestCommand(t, m, "echo remove-this")
		m, _ = executeTestCommand(t, m, "about")
		about := ansi.Strip(newWelcomeModel(m).View().Content)
		require.Equal(t, 1, strings.Count(about, "● Virtual mode — prototype"))
		m, _ = executeTestCommand(t, m, command)
		view := ansi.Strip(newWelcomeModel(m).View().Content)
		require.Contains(t, view, "▄█▀▀▀█▄")
		require.NotContains(t, view, "Virtual mode")
		require.Equal(t, 1, strings.Count(view, "Ask Moxy AI > "))
		require.NotContains(t, view, "[virtual]")
		require.Equal(t, 1, strings.Count(view, config.AppTagline))
		require.Less(t, strings.Index(view, config.AppTagline), strings.Index(view, "Ask Moxy AI > "))
		require.NotContains(t, view, "remove-this")
		require.True(t, m.input.Focused())
	}
}

func TestLogoMotionRejectsStaleTicks(t *testing.T) {
	var motion logoMotion
	require.NotNil(t, motion.start(1, true))
	first := logoTick{serial: motion.serial, sweep: true}
	require.NotNil(t, motion.start(3, false))
	require.Nil(t, motion.advance(first))
	require.Equal(t, 3, motion.frame)
	for i := 1; i <= 5; i++ {
		if i == 1 {
			motion.start(1, true)
		}
		require.Equal(t, i, motion.frame)
		motion.advance(logoTick{serial: motion.serial, sweep: true})
	}
	require.Zero(t, motion.frame)
}

func TestWelcomeTypingPreservesInput(t *testing.T) {
	m := newReadyTestModel(t)
	w := welcomeModel{Model: m}
	before := ansi.Strip(m.viewport.GetContent())
	updated, _ := w.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	w = updated.(welcomeModel)
	require.Equal(t, 1, w.logo.frame)
	require.Contains(t, ansi.Strip(w.View().Content), "▄█▀▀▀█▄")
	updated, _ = w.Update(logoTick{serial: w.logo.serial})
	w = updated.(welcomeModel)
	require.Zero(t, w.logo.frame)
	m = w.Model.(Model)
	require.Equal(t, "h", m.input.Value())
	require.True(t, m.input.Focused())
	require.Equal(t, before, ansi.Strip(m.viewport.GetContent()))
	require.True(t, m.output.IsEmpty())
}

func TestWelcomeMotionAndResize(t *testing.T) {
	m := newReadyTestModel(t)
	m.ready = false
	w := welcomeModel{Model: m}
	require.Empty(t, w.View().Content)
	next, _ := w.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	w = next.(welcomeModel)
	require.Equal(t, 1, w.logo.frame)
	plain := ansi.Strip(w.View().Content)
	for frame := 1; frame <= 5; frame++ {
		w.logo.frame = frame
		require.Equal(t, plain, ansi.Strip(w.View().Content))
	}
	next, _ = w.Update(tea.WindowSizeMsg{Width: 25, Height: 15})
	w = next.(welcomeModel)
	require.Zero(t, w.logo.frame)
	require.Equal(t, w.Model.View().Content, w.View().Content)
}

func TestWelcomeStillAndScrolling(t *testing.T) {
	t.Setenv("SORTY_REDUCE_MOTION", "1")
	m := newReadyTestModel(t)
	w := newWelcomeModel(m)
	next, _ := w.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	require.Zero(t, next.(welcomeModel).logo.frame)
	for range 10 {
		m, _ = executeTestCommand(t, m, "help")
	}
	require.False(t, m.viewport.AtTop())
	require.Equal(t, m.View().Content, newWelcomeModel(m).View().Content)
}

func TestWelcomeLeavesUnrecognizedTextAlone(t *testing.T) {
	m := newReadyTestModel(t)
	for _, content := range []string{"", "hello", "echo\n\n\n\n\n" + config.AppTagline, config.AppTagline} {
		require.Equal(t, content, welcomeModel{}.welcomeContent(content, m))
	}
}
