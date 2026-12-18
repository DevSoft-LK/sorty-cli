package shell

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestMoxyAvatarFitsWordmark(t *testing.T) {
	for frame := 0; frame <= 5; frame++ {
		mark := renderWordmark(frame)
		require.Equal(t, mark, welcomeWordmark(51, frame))
		lines := strings.Split(welcomeWordmark(52, frame), "\n")
		require.Len(t, lines, 5)
		require.Contains(t, ansi.Strip(lines[0]), "█▄   ▄█")
		for i, line := range strings.Split(mark, "\n") {
			require.Equal(t, 52, lipgloss.Width(lines[i]))
			require.True(t, strings.HasSuffix(lines[i], line))
		}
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
