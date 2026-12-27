package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestMoxyAvatarFitsWordmark(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	for _, tc := range []struct{ width, height, avatarWidth, rows int }{
		{60, 24, 24, 12}, {68, 22, 32, 12}, {116, 39, 32, 12},
	} {
		for frame := 0; frame <= 5; frame++ {
			mark := strings.Split(renderWordmark(frame), "\n")
			for pose := moxyRest; pose <= moxyThumb; pose++ {
				banner := renderFullBanner(tc.width, tc.height, frame, pose)
				lines := strings.Split(banner, "\n")
				require.Len(t, lines, tc.rows)
				for _, line := range lines {
					require.Equal(t, tc.width, lipgloss.Width(line))
				}
				// All five letter rows must start in the same column for every pose.
				avatar := bannerMoxy(tc.avatarWidth, pose)
				require.Len(t, avatar, tc.rows)
				for i, line := range lines {
					require.True(t, strings.Contains(line, avatar[i]+" "))
				}
				for _, row := range mark {
					require.Contains(t, banner, " "+row)
				}
			}
		}
	}
}

func TestMoxyResolutionAndMotion(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("SORTY_REDUCE_MOTION", "")
	m := newTestModel(t)
	m.input.SetValue("echo Hello")
	for _, tc := range []struct{ width, height, rows int }{
		{61, 24, 12}, {76, 35, 12}, {77, 21, 12}, {77, 22, 12}, {80, 24, 12},
		{116, 44, 12}, {117, 38, 12}, {117, 39, 12}, {140, 50, 12}, {80, 24, 12},
	} {
		m = resizeTestModel(t, m, tc.width, tc.height)
		require.Equal(t, tc.rows, lipgloss.Height(m.banner))
		require.Equal(t, "echo Hello", m.input.Value())
		w := newWelcomeModel(m)
		original := w.View().Content
		for pose := moxyLift; pose <= moxyThumb; pose++ {
			w.moxy.frames = []moxyFrame{{pose: pose}}
			view := w.View().Content
			require.Truef(t, view != original, "pose %d did not animate at %d x %d", pose, tc.width, tc.height)
			require.Equal(t, lipgloss.Height(original), lipgloss.Height(view))
			require.LessOrEqual(t, lipgloss.Width(view), tc.width-1)
			require.Equal(t, 1, strings.Count(ansi.Strip(view), "Ask Moxy AI > echo Hello"))
		}
	}
}

func TestMoxyGreetingThenIdle(t *testing.T) {
	var motion moxyMotion
	require.NotNil(t, motion.play(moxyGreeting[:]))
	first := motion.serial
	for _, want := range []moxyPose{
		moxyRest, moxyLift, moxyWaveOut, moxyWaveIn, moxyWaveOut, moxyWaveIn, moxyLift,
		moxyRest, moxyBlink, moxyRest, moxyThumb, moxyRest, moxyBlink,
	} {
		require.Equal(t, want, motion.pose())
		require.NotNil(t, motion.advance(motion.serial))
	}
	require.Equal(t, moxyRest, motion.pose())
	require.Nil(t, motion.advance(first))
	for _, art := range miniFrames() {
		for pose := moxyLift; pose <= moxyThumb; pose++ {
			require.NotEqual(t, art[moxyRest], art[pose])
		}
	}
}

func TestMoxyTicksPreserveInputAndStopWhenHidden(t *testing.T) {
	w := welcomeModel{Model: newTestModel(t)}
	update := func(msg tea.Msg) {
		next, _ := w.Update(msg)
		w = next.(welcomeModel)
	}
	update(tea.WindowSizeMsg{Width: 61, Height: 40})
	require.NotEmpty(t, w.moxy.frames)
	update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	original := w.View().Content
	for range len(moxyGreeting) + len(moxyIdle) {
		update(w.moxy.serial)
		view := w.View().Content
		require.Equal(t, strings.Count(original, "\n"), strings.Count(view, "\n"))
		require.Equal(t, original[strings.LastIndex(original, "\n"):], view[strings.LastIndex(view, "\n"):])
		require.Equal(t, "h", w.Model.(Model).input.Value())
		require.True(t, w.Model.(Model).input.Focused())
	}
	stale := w.moxy.serial
	update(tea.WindowSizeMsg{Width: 60, Height: 40})
	require.Empty(t, w.moxy.frames)
	require.Equal(t, w.Model.View().Content, w.View().Content)
	update(tea.WindowSizeMsg{Width: 100, Height: 40})
	update(stale)
	require.Equal(t, moxyRest, w.moxy.pose())
	update(tea.WindowSizeMsg{Width: 100, Height: 4})
	require.Empty(t, w.moxy.frames)
}

func TestMoxyClearRestartsOneGreeting(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	for _, cmd := range []string{"clear", "cls"} {
		m, _ := executeTestCommand(t, newReadyTestModel(t), "orgnize")
		m.input.SetValue(cmd)
		w := welcomeModel{Model: m}
		w.moxy.play(moxyIdle[:])
		stale := w.moxy.serial
		next, _ := w.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		next, _ = next.Update(stale)
		w = next.(welcomeModel)
		require.Equal(t, moxyGreeting[:], w.moxy.frames)
		plain := ansi.Strip(w.View().Content)
		require.Equal(t, 1, strings.Count(plain, "Ask Moxy AI > "))
		require.Equal(t, 1, strings.Count(plain, "▄█▀▀▀█▄"))
		require.NotContains(t, plain, "orgnize")
		require.True(t, w.Model.(Model).input.Focused())
	}
}

func TestLiveMoxyPrompt(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	m := newReadyTestModel(t)
	require.Equal(t, "Ask Moxy AI > ", ansi.Strip(m.input.Prompt))
	width := lipgloss.Width(m.input.Prompt)
	for _, cmd := range []string{"about", "orgnize", "another-unknown"} {
		m, _ = executeTestCommand(t, m, cmd)
		require.Equal(t, "Ask Moxy AI > ", ansi.Strip(m.input.Prompt))
		require.Equal(t, width, lipgloss.Width(m.input.Prompt))
		history := ansi.Strip(m.output.Content())
		require.Contains(t, history, "Ask Moxy AI > "+cmd)
		require.NotContains(t, history, "sorty / > ")
		require.NotContains(t, history, "[virtual]")
	}
	next, _ := m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	m = next.(Model)
	require.Contains(t, ansi.Strip(m.input.Prompt), "Ask Moxy AI > ")
	for _, size := range []int{24, 12, 3, 100} {
		m = resizeTestModel(t, m, size, 30)
		require.Equal(t, "a", m.input.Value())
		require.LessOrEqual(t, lipgloss.Width(m.input.Prompt)+m.input.Width(), size-1)
	}
}

func TestMoxyMotionSettings(t *testing.T) {
	for _, env := range []string{"SORTY_REDUCE_MOTION", "NO_COLOR"} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("NO_COLOR", "")
			t.Setenv(env, "1")
			next, _ := newWelcomeModel(newTestModel(t)).Update(tea.WindowSizeMsg{Width: 100, Height: 40})
			w := next.(welcomeModel)
			require.Empty(t, w.moxy.frames)
			require.Zero(t, w.logo.frame)
			if env == "NO_COLOR" {
				require.Contains(t, ansi.Strip(w.View().Content), "Ask Moxy AI > ")
			} else {
				require.Contains(t, w.View().Content, miniFrames()[1][moxyRest][6])
			}
		})
	}
}

func TestFastTypingKeepsOnlyLatestHighlight(t *testing.T) {
	var motion logoMotion
	require.NotNil(t, motion.start(1, false))
	first := logoTick{serial: motion.serial}
	require.Nil(t, motion.start(2, false))
	require.Nil(t, motion.start(3, false))
	require.Equal(t, 1, motion.frame)
	require.NotNil(t, motion.advance(first))
	require.Equal(t, 3, motion.frame)
	require.Nil(t, motion.advance(first))
	require.Equal(t, 3, motion.frame)
	require.Nil(t, motion.advance(logoTick{serial: motion.serial}))
	require.Zero(t, motion.frame)
}

func TestClearCancelsPendingHighlight(t *testing.T) {
	var motion logoMotion
	motion.start(2, false)
	stale := logoTick{serial: motion.serial}
	motion.start(4, false)
	require.NotNil(t, motion.start(1, true))
	require.Nil(t, motion.advance(stale))
	require.Equal(t, 1, motion.frame)
	require.Zero(t, motion.pending)
}
