package shell

import (
	"image/color"
	"os"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/terminal/moxy"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// Keep the live label stable while command results change its accent.
func (m *Model) setPrompt(status command.ResultStatus) {
	m.lastStatus = status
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

var miniFrames = sync.OnceValue(func() [2][6][]string {
	var frames [2][6][]string
	for pose, img := range moxy.Mini() {
		for version, width := range []int{24, 32} {
			for y := 0; y < 24; y += 2 {
				var line strings.Builder
				for x := range width {
					sx := (2*x + 1) * 32 / (2 * width)
					top, bottom := img.NRGBAAt(sx, y), img.NRGBAAt(sx, y+1)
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
	if m.output.IsEmpty() || m.height < 4 || m.viewport.Width() < 10 || os.Getenv("NO_COLOR") != "" {
		return 0
	}
	if m.height >= 20 && m.viewport.Width() >= 26 {
		return 12
	}
	return 1
}

func (m Model) companion(pose moxyPose) string {
	rows := m.companionRows()
	if rows == 0 {
		return ""
	}
	if rows == 1 {
		faces := [...]string{"[o.o]", "[o.o]/", "[^.^]/", "[^.^]\\", "[-.-]", "[^.^] +"}
		if m.lastStatus == command.StatusError {
			return warningStyle.Render("[o.o] ?") + "\n"
		}
		return accentStyle.Render(faces[pose]) + "\n"
	}
	lines := bannerMoxy(m.viewport.Width()-2, pose)
	if m.lastStatus == command.StatusError {
		lines = append([]string(nil), lines...)
		lines[1] += warningStyle.Render(" ?")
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
