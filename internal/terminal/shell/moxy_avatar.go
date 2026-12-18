package shell

import (
	_ "embed"
	"os"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// Use a fixed-width face only on the live line. Leave room to edit on small screens.
func (m *Model) setPrompt(status command.ResultStatus) {
	m.lastStatus = status
	label := prompt
	width := m.viewport.Width()
	switch {
	case width >= 24:
		face := "▟•‿•▙"
		switch status {
		case command.StatusInfo, command.StatusSuccess:
			face = "▟^‿^▙"
		case command.StatusError:
			face = "▟o.o▙"
		case command.StatusWarning, command.StatusCancelled:
			face = "▟-.-▙"
		}
		if os.Getenv("NO_COLOR") != "" {
			face = "=^.^="
		}
		label = face + " " + label
	case width < 4:
		label = ""
	case width < 14:
		label = "> "
	}
	m.input.Prompt = accentStyle.Render(label)
}

// Center the five-row wordmark in the seven existing rows above the tagline.
func welcomeWordmark(frame int, pose moxyPose) []string {
	mark := strings.Split(renderWordmark(frame), "\n")
	rows := make([]string, 7)
	padding := strings.Repeat(" ", lipgloss.Width(mark[0]))
	for i, avatar := range moxyArt[pose] {
		letters := padding
		if i > 0 && i <= len(mark) {
			letters = mark[i-1]
		}
		rows[i] = avatar + "   " + letters
	}
	return rows
}

// Render the small set of poses once, outside the input and animation loops.
var moxyArt = func() [moxyCurl + 1][]string {
	var art [moxyCurl + 1][]string
	for i := range art {
		art[i] = renderMoxy(moxyPixels(moxyPose(i)))
	}
	return art
}()

func moxyPixels(pose moxyPose) []string {
	rows := []string{
		".....v.......v..b...",
		".....vp.....pv..h...",
		"....vvrppppprvp.h...",
		"....ppvvppppppph....",
		"...ppllllpllllpsb...",
		"...pllklllllklsbbh..",
		"...pllklllllklsbbh..",
		"...prrlklllkrrpsh...",
		".ww.ppllkkkllphh.ww.",
		"..p..ppplllhhp...p..",
		"..ppp.ppvvppp.pppp..",
		"..pp.ppvpppvpp.ppp..",
		".p.ppp.pv.vp.ppp..p.",
		"..p...pp...pp....p..",
	}
	switch pose {
	case moxyLift, moxyWaveOut, moxyWaveIn:
		rows[8] = "..p" + rows[8][3:]
		if pose == moxyLift {
			rows[6] = ".ww" + rows[6][3:]
			rows[7] = "..p" + rows[7][3:]
			break
		}
		hand, arm := "ww.", ".p."
		if pose == moxyWaveIn {
			hand, arm = ".ww", "..p"
		}
		rows[4] = hand + rows[4][3:]
		rows[5] = arm + rows[5][3:]
		rows[6] = "..pplklklllklksbbh.."
		rows[7] = "..p" + rows[7][3:]
	case moxyBlink:
		rows[5] = "...pllllllllllsbbh.."
		rows[6] = "...pllkklllkklsbbh.."
	case moxyCurl:
		rows[11] = ".pp..ppvpppvpp..ppp."
		rows[12] = "p..ppp.pv.vp.ppp...p"
		rows[13] = ".p....pp...pp.....p."
	}
	return rows
}

// Each embedded sheet contains six indexed Studio poses in moxyPose order.
// Only decode a sheet when the terminal has enough room to use it.
//
//go:embed moxy/detail.txt
var detailSheet string

//go:embed moxy/studio.txt
var studioSheet string

var detailedMoxy = sync.OnceValue(func() [][]string { return renderSheet(detailSheet) })
var studioMoxy = sync.OnceValue(func() [][]string { return renderSheet(studioSheet) })

func renderSheet(sheet string) [][]string {
	frames := strings.Split(strings.TrimSpace(strings.ReplaceAll(sheet, "\r\n", "\n")), "\n\n")
	art := make([][]string, len(frames))
	for i, frame := range frames {
		art[i] = renderMoxy(strings.Split(frame, "\n"))
	}
	return art
}

// Each terminal cell holds two vertical pixels. A dot leaves the terminal background visible.
func renderMoxy(rows []string) []string {
	colors := map[byte]string{
		'v': "#B58BFF", 'p': "#9659E1", 's': "#673FA0", 'r': "#F6A2C7",
		'w': "#FFF1CA", 'l': "#FFD9E4", 'b': "#77C8FA", 'h': "#9398BD", 'k': "#20162D",
		'1': "#151028", '2': "#382056", '3': "#543093", '4': "#7047C8",
		'5': "#9255DF", '6': "#B58BFF", '7': "#DBB7FF", '8': "#EF9CCE",
		'9': "#FFCFDF", 'A': "#FFE6E5", 'B': "#FF88A9", 'C': "#FF6896",
		'D': "#343150", 'E': "#666184", 'F': "#AAA6CE", 'g': "#77C8FA",
		'W': "#FFF1CA", 'x': "#CC759F",
	}
	lines := make([]string, len(rows)/2)
	for i := range lines {
		top, bottom := rows[2*i], rows[2*i+1]
		var line strings.Builder
		for x := 0; x < len(top); {
			hi, lo := top[x], bottom[x]
			end := x + 1
			for end < len(top) && top[end] == hi && bottom[end] == lo {
				end++
			}
			glyph := "▀"
			style := lipgloss.NewStyle()
			switch {
			case hi == '.' && lo == '.':
				line.WriteString(strings.Repeat(" ", end-x))
				x = end
				continue
			case hi == '.':
				glyph = "▄"
				hi = lo
			case lo == hi:
				glyph = "█"
			case lo != '.':
				style = style.Background(lipgloss.Color(colors[lo]))
			}
			line.WriteString(style.Foreground(lipgloss.Color(colors[hi])).Render(strings.Repeat(glyph, end-x)))
			x = end
		}
		lines[i] = line.String()
	}
	return lines
}
