package shell

import (
	"image/color"
	"os"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/terminal/moxy"
	"github.com/charmbracelet/x/ansi"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// Keep the live label stable while command results change its accent.
func (m *Model) setPrompt(status command.ResultStatus) {
	m.lastStatus = status
	if status == "" {
		m.reaction = ""
		m.greeting = false
	}
	label := prompt
	switch width := m.viewport.Width(); {
	case width < 4:
		label = ""
	case width < 18:
		label = "> "
	}
	style := accentStyle
	if os.Getenv("NO_COLOR") == "" {
		switch status {
		case command.StatusError:
			style = style.Foreground(lipgloss.Color("#FF88A9"))
		case command.StatusWarning, command.StatusCancelled:
			style = style.Foreground(lipgloss.Color("#FFCA80"))
		case command.StatusInfo, command.StatusSuccess:
			style = style.Foreground(lipgloss.Color("#53E4F2"))
		}
	}
	m.input.Prompt = style.Render(label)
}

var miniFrames = sync.OnceValue(func() [3][6][]string {
	var frames [3][6][]string
	for pose, img := range moxy.Mini() {
		for version, width := range []int{24, 32, 22} {
			height := 24
			if version == 2 {
				height = 16
			}
			for y := 0; y < height; y += 2 {
				var line strings.Builder
				for x := range width {
					sx := (2*x + 1) * 32 / (2 * width)
					top, bottom := img.NRGBAAt(sx, (2*y+1)*12/height), img.NRGBAAt(sx, (2*y+3)*12/height)
					line.WriteString(pixelPair(top, bottom))
				}
				frames[version][pose] = append(frames[version][pose], line.String())
			}
		}
	}
	return frames
})

// Keep the live avatar outside the scrolling command history.
func (m Model) companionRows() int {
	if m.hint != "" && m.height >= 4 && m.viewport.Width() >= 10 {
		if m.sideHint() {
			if m.height < 28 && !m.showHintMark() {
				return 8
			}
			return 12
		}
		return len(m.compactHint())
	}
	if m.output.IsEmpty() || m.height < 4 || m.viewport.Width() < 10 || os.Getenv("NO_COLOR") != "" {
		return 0
	}
	if m.height >= 20 && m.viewport.Width() >= 26 {
		return 12
	}
	return 1
}

func (m Model) sideHint() bool {
	return m.height >= 20 && m.viewport.Width() >= 48 && os.Getenv("NO_COLOR") == ""
}

func (m Model) showHintMark() bool {
	return m.reaction == "?" && m.viewport.Width() >= 68
}

func (m Model) compactHint() []string {
	prefix := "Moxy AI  "
	if m.viewport.Width() >= 24 && os.Getenv("NO_COLOR") == "" {
		prefix = "[o.o] Moxy AI  "
	}
	lines := strings.Split(ansi.Wrap(prefix+m.hint, m.viewport.Width(), ""), "\n")
	return lines[:min(len(lines), m.height-2)]
}

func (m Model) companion(pose moxyPose) string {
	raised := pose == moxyBob
	if raised {
		pose = moxyRest
	}
	rows := m.companionRows()
	if rows == 0 {
		return ""
	}
	if m.hint != "" {
		if !m.sideHint() {
			return accentStyle.Render(strings.Join(m.compactHint(), "\n")) + "\n"
		}
		art := bannerMoxy(32, pose)
		if rows == 8 {
			art = miniFrames()[2][pose]
		}
		lines := append([]string(nil), art...)
		if m.showHintMark() {
			top := 2
			if raised {
				top--
			}
			for i := range lines {
				mark := "       "
				if i >= top && i-top < len(marks["?"]) {
					mark = marks["?"][i-top]
				}
				lines[i] += welcomeText(" "+mark, "#53E4F2")
			}
		}
		hint := strings.Split(ansi.Wrap(m.hint, m.viewport.Width()-lipgloss.Width(lines[0])-3, ""), "\n")
		hint = hint[:min(len(hint), len(lines)-1)]
		top := (len(lines) - len(hint) - 1) / 2
		lines[top] += "   " + accentStyle.Render("Moxy AI")
		for i, row := range hint {
			lines[top+1+i] += "   " + welcomeText(row, "#53E4F2")
		}
		return strings.Join(lines, "\n") + "\n"
	}
	if rows == 1 {
		faces := [...]string{"[o.o]", "[o.o]/", "[^.^]/", "[^.^]\\", "[-.-]", "[^.^] +"}
		if m.reaction != "" {
			return accentStyle.Render("[o.o] ") + welcomeText(m.reaction, "#53E4F2") + "\n"
		}
		return accentStyle.Render(faces[pose]) + "\n"
	}
	space := 2
	if m.viewport.Width() >= 32 {
		space = 8
	}
	lines := bannerMoxy(m.viewport.Width()-space, pose)
	if m.reaction != "" {
		lines = append([]string(nil), lines...)
		top := 2
		if raised {
			top--
		}
		if space == 2 {
			lines[top] += welcomeText(" "+m.reaction, "#53E4F2")
		} else {
			for i, row := range marks[m.reaction] {
				lines[top+i] += welcomeText(" "+row, "#53E4F2")
			}
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func pixelPair(top, bottom color.NRGBA) string {
	if top.A == 0 && bottom.A == 0 {
		return " "
	}
	style := lipgloss.NewStyle()
	if top.A == 0 {
		return style.Foreground(bottom).Render("▄")
	}
	if bottom.A != 0 {
		style = style.Background(bottom)
	}
	return style.Foreground(top).Render("▀")
}
