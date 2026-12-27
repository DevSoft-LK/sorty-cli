package shell

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const rippleFrames = 12 // Opening pose followed by eleven moving frames.

// A zero frame keeps the wordmark still. A new action invalidates older ticks.
type logoMotion struct {
	frame   int
	serial  uint64
	typing  bool
	pending int
	waiting bool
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
	m.waiting = false
	m.pending = 0
	m.serial++
	m.frame = frame
	if frame == 0 {
		return nil
	}
	delay := 320 * time.Millisecond
	if sweep {
		delay = 130 * time.Millisecond
	}
	msg := logoTick{serial: m.serial, sweep: sweep}
	return tea.Tick(delay, func(time.Time) tea.Msg { return msg })
}

func (m *logoMotion) advance(tick logoTick) tea.Cmd {
	if tick.serial != m.serial {
		return nil
	}
	if m.waiting {
		return m.start(1, true)
	}
	if m.frame == 0 {
		return nil
	}
	if tick.sweep {
		if m.frame < rippleFrames {
			return m.start(m.frame+1, true)
		}
		m.start(0, false)
		m.waiting = true
		next := logoTick{serial: m.serial, sweep: true}
		return tea.Tick(8*time.Second, func(time.Time) tea.Msg { return next })
	}
	m.typing = false
	return m.start(m.pending, false)
}

// Each cell contains a top and bottom pixel. Moving by half a row keeps
// every stroke intact without shifting the surrounding terminal layout.
func dipLetter(rows *[5][5]string, letter, pixels int) {
	const blocks = " ▀▄█"
	glyphs := []rune(blocks)
	for y := len(rows) - 1; y >= 0; y-- {
		line := []rune(rows[y][letter])
		above := make([]rune, len(line))
		if y > 0 {
			above = []rune(rows[y-1][letter])
		}
		for x, cell := range line {
			top, bottom := 0, 0
			if above[x] == '▄' || above[x] == '█' {
				top = 1
			}
			if cell == '▀' || cell == '█' {
				bottom = 2
			}
			if pixels == 2 {
				line[x] = ' '
				if y > 0 {
					line[x] = above[x]
				}
			} else {
				line[x] = glyphs[top+bottom]
			}
		}
		rows[y][letter] = string(line)
	}
}

func renderWordmark(frame int) string {
	return animatedWordmark(frame, false)
}

func animatedWordmark(frame int, ripple bool) string {
	rows := [...][5]string{
		{"▄█▀▀▀█▄", "      ", "      ", " ██   ", "      "},
		{"▀█▄▄▄▄ ", "▄█▀▀█▄", "██▄▀▀▀", "▀██▀▀ ", "██  ██"},
		{"▄▄   ██", "██  ██", "██    ", " ██ ▄▄", "██  ██"},
		{" ▀▀▀▀▀ ", " ▀▀▀▀ ", "▀▀    ", "  ▀▀▀ ", " ▀▀▀██"},
		{"       ", "      ", "      ", "      ", " ▀▀▀▀ "},
	}
	colors := [...]string{"#B58BFF", "#77C8FA", "#B58BFF", "#77C8FA", "#B58BFF"}
	if ripple {
		for j := range colors {
			phase := frame - 1 - 2*j
			if phase < 1 || phase > 3 {
				continue
			}
			pixels := 1
			// The descender of y already occupies the last half-row.
			if phase == 2 && j < 4 {
				pixels = 2
			}
			dipLetter(&rows, j, pixels)
			colors[j] = "#9EA6FF"
			if phase == 2 {
				colors[j] = "#C7BAFF"
			}
		}
	} else if frame > 0 && frame <= len(colors) {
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
