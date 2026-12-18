package shell

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// welcomeWordmark keeps the five-row banner intact. Only the letters animate.
func welcomeWordmark(width, frame int) string {
	mark := renderWordmark(frame)
	if width < 52 {
		return mark
	}

	fur := lipgloss.NewStyle().Foreground(lipgloss.Color("#B58BFF")).Render
	headset := lipgloss.NewStyle().Foreground(lipgloss.Color("#77C8FA")).Render
	moxy := [...]string{
		fur("   █▄   ▄█   ") + headset("█"),
		fur("  ▄███████▄ ") + headset("█ "),
		" " + headset("█") + fur("██ ███ ██") + headset("██ "),
		fur("  ▀███▄▀▀") + headset("▄▄█  "),
		fur("▄▀▀▄█▀█▀█▄▀▀▄ "),
	}
	rows := strings.Split(mark, "\n")
	for i, avatar := range moxy {
		rows[i] = avatar + "   " + rows[i]
	}
	return strings.Join(rows, "\n")
}
