package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func ink(hex, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render(s)
}

func center(s string, w int) string {
	n := max(0, w-lipgloss.Width(s))
	return strings.Repeat(" ", n/2) + s + strings.Repeat(" ", n-n/2)
}

func (m model) View() tea.View {
	if m.done {
		return tea.NewView("MoxyAI preview closed.")
	}
	if m.width < 2 || m.height < 1 {
		return tea.NewView("")
	}
	width := min(m.width-1, 96)
	note := func(s string) tea.View {
		return tea.NewView(ansi.Truncate(s, width, ""))
	}
	if m.support.Protocol == tea.ImageProtocolAuto {
		return note("MoxyAI   Checking graphics support...")
	}

	// Reserve equal slots so switching size or pose never shifts the controls.
	const gap = 2
	slot, rows := 20, 1
	for i := range m.sizes {
		slot = max(slot, m.sizes[i].cols+2)
		rows = max(rows, m.sizes[i].rows)
	}
	show := []int{0, 1, 2}
	if m.selection != 0 {
		show = []int{m.selection - 1}
	} else if width < 3*slot+2*gap {
		show = []int{1}
	}
	if m.support.Protocol == tea.ImageProtocolHalfBlocks && m.src[0].Bounds().Dx() == 32 && width >= 32 && m.height >= 13 {
		v := tea.NewView(center("Text fallback   R wave   Q quit", width) + strings.Repeat("\n ", 12))
		if !m.hidden {
			v.Images = []tea.Image{{Image: m.src[animation[m.step].pose], Width: 32, Height: 12, X: (width - 32) / 2, Y: 1, Fit: tea.FitStretch}}
		}
		if m.height >= 15 {
			v.Content += "\n" + center("Space play/pause  N step  H hide", width)
		}
		return v
	}
	if width < slot || m.height < rows+8 {
		return note(fmt.Sprintf("Resize to %dx%d or larger  /  q quit", slot+1, rows+8))
	}
	slot = min(max(slot, 30), (width-gap*(len(show)-1))/len(show))
	left := (width - len(show)*slot - (len(show)-1)*gap) / 2
	pose := animation[m.step].pose
	names := [...]string{"Rest", "Lift", "Wave out", "Wave in", "Blink", "Curl"}
	if m.src[0].Bounds().Dx() == 32 {
		names[5] = "Thumbs up"
	}
	status := names[pose]
	if m.paused {
		status += "  /  paused"
	}
	if m.hidden {
		status = "Hidden"
	}
	protocol := m.support.Protocol.String()
	if m.support.Protocol == tea.ImageProtocolHalfBlocks {
		protocol = "Text fallback"
	}
	header := "MoxyAI  /  " + protocol
	if width >= 54 {
		header = fmt.Sprintf("MoxyAI   /   %s   /   %dx%d px per cell", protocol, m.support.CellWidth, m.support.CellHeight)
	}
	const purple, muted, lavender = "#BD96FF", "#9DAFCC", "#DCC9FF"
	lines := []string{ink(purple, center(ansi.Truncate(header, width, ""), width)), ""}
	top := len(lines)
	blank := strings.Repeat(" ", slot)
	stage := lipgloss.NewStyle().Background(lipgloss.Color("#100F20")).Render(blank)
	gutter := strings.Repeat(" ", gap)
	prefix := strings.Repeat(" ", left)
	for range rows {
		lines = append(lines, prefix+strings.Repeat(stage+gutter, len(show)-1)+stage)
	}

	var view tea.View
	var labels []string
	for j, i := range show {
		p := &m.sizes[i]
		label := fmt.Sprintf("%d   %dx%d", i+1, p.size.X, p.size.Y)
		if protocol == "Text fallback" && p.size.X == 32 {
			label = "32 x 12 cells"
		}
		labels = append(labels, ink(lavender, center(label, slot)))
		if !m.hidden {
			view.Images = append(view.Images, tea.Image{
				Image: p.frames[pose],
				X:     left + j*(slot+gap) + (slot-p.cols)/2, Y: top + (rows-p.rows)/2,
				Width: p.cols, Height: p.rows, Fit: tea.FitStretch,
			})
		}
	}
	lines = append(lines, prefix+strings.Join(labels, gutter), "", ink(purple, center(status, width)))
	controls := []string{"0 all   1-3 solo   Space play/pause   N step   R wave   H hide   Q quit"}
	if m.support.Protocol == tea.ImageProtocolSixel && width >= 48 {
		controls = append(controls, "Blank? Run go run ./prototypes/moxy -blocks")
	}
	if width < 72 {
		controls = []string{"0 all  1-3 solo", "Space play  N step", "R wave H hide Q quit"}
	}
	for _, help := range controls {
		lines = append(lines, ink(muted, center(ansi.Truncate(help, width, ""), width)))
	}
	view.Content = strings.Join(lines, "\n")
	return view
}
