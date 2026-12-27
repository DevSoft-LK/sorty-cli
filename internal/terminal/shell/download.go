package shell

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/charmbracelet/x/ansi"
)

const downloadSteps = 25

// Associate each tick with its job so cancelled ticks cannot advance a retry.
type downloadTick struct {
	job  *command.Download
	step int
}

func (m Model) nextDownloadTick() tea.Cmd {
	tick := downloadTick{m.download, m.progress + 1}
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return tick })
}

func (m Model) downloadBar() string {
	width := m.viewport.Width()
	label := fmt.Sprintf("%3d%%", 100*m.progress/downloadSteps)
	if width < 9 {
		return ansi.Truncate(strings.TrimSpace(label), width, "")
	}
	if width >= 32 {
		label += "   Esc cancel"
	}
	size := min(40, width-len(label)-2)
	filled := size * m.progress / downloadSteps
	phase := m.progress
	if os.Getenv("SORTY_REDUCE_MOTION") == "1" || os.Getenv("NO_COLOR") != "" {
		phase = 0
	}
	return welcomeText(downloadWave(filled, phase), "#C4BFFF") +
		welcomeText(strings.Repeat("─", size-filled), "#8444CC") + "  " + label
}

// Braille cells give us two horizontal samples and four heights per column.
// Shift by one dot per tick, independently of the growing progress boundary.
func downloadWave(width, phase int) string {
	const period = 12
	dots := [2][4]rune{{1, 2, 4, 64}, {8, 16, 32, 128}}
	var wave strings.Builder
	for x := 0; x < width; x++ {
		cell := rune(0x2800)
		for col := range dots {
			sample := (2*x + col - phase%period + period) % period
			row := int(math.Round(1.5 - 1.4*math.Sin(2*math.Pi*float64(sample)/period)))
			cell |= dots[col][row]
		}
		wave.WriteRune(cell)
	}
	return wave.String()
}

func (m Model) finishDownload(r command.Result) Model {
	m.download = nil
	m.setPrompt(r.Status)
	m.hint = r.Hint
	m.reaction = reactionFor(r)
	m.output.Append(renderResult(r) + "\n")
	m.refreshOutput()
	return m
}
