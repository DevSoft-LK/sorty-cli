package shell

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// A zero frame keeps the wordmark still. A new action invalidates older ticks.
type logoMotion struct {
	frame   int
	serial  uint64
	typing  bool
	pending int
}

type logoTick struct {
	serial uint64
	sweep  bool
}

func (m *logoMotion) start(frame int, sweep bool) tea.Cmd {
	// While a typing highlight is visible, remember only the newest edit.
	// The input model continues to process every keystroke immediately.
	if m.typing && !sweep && frame != 0 {
		m.pending = frame
		return nil
	}
	m.typing = !sweep && frame != 0
	m.pending = 0
	m.serial++
	m.frame = frame
	if frame == 0 {
		return nil
	}
	delay := 320 * time.Millisecond
	if sweep {
		delay = 240 * time.Millisecond
	}
	msg := logoTick{serial: m.serial, sweep: sweep}
	return tea.Tick(delay, func(time.Time) tea.Msg { return msg })
}

func (m *logoMotion) advance(tick logoTick) tea.Cmd {
	if tick.serial != m.serial || m.frame == 0 {
		return nil
	}
	if tick.sweep && m.frame < 5 {
		return m.start(m.frame+1, true)
	}
	m.typing = false
	return m.start(m.pending, false)
}

func renderWordmark(frame int) string {
	rows := [...][5]string{
		{"▄█▀▀▀█▄", "      ", "      ", " ██   ", "      "},
		{"▀█▄▄▄▄ ", "▄█▀▀█▄", "██▄▀▀▀", "▀██▀▀ ", "██  ██"},
		{"▄▄   ██", "██  ██", "██    ", " ██ ▄▄", "██  ██"},
		{" ▀▀▀▀▀ ", " ▀▀▀▀ ", "▀▀    ", "  ▀▀▀ ", " ▀▀▀██"},
		{"       ", "      ", "      ", "      ", " ▀▀▀▀ "},
	}
	colors := [...]string{"#B58BFF", "#77C8FA", "#B58BFF", "#77C8FA", "#B58BFF"}
	if frame > 0 && frame <= len(colors) {
		colors[frame-1] = "#9EA6FF"
	}
	var styles [5]lipgloss.Style
	for i, color := range colors {
		styles[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	}
	var out strings.Builder
	for i, row := range rows {
		if i > 0 {
			out.WriteByte('\n')
		}
		for j, glyph := range row {
			if j > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(styles[j].Render(glyph))
		}
	}
	return out.String()
}
