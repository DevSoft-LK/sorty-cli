package shell

import (
	"os"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

// welcomeModel decorates the inline view only. The shell owns focus, commands,
// output, cursor positioning and scrolling.
type welcomeModel struct {
	tea.Model
	logo  logoMotion
	still bool
}

func newWelcomeModel(model tea.Model) welcomeModel {
	return welcomeModel{
		Model: model,
		still: os.Getenv("SORTY_REDUCE_MOTION") == "1" || os.Getenv("NO_COLOR") != "",
	}
}

func (w welcomeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if tick, ok := msg.(logoTick); ok {
		cmd := w.logo.advance(tick)
		return w, cmd
	}
	before, hadModel := w.Model.(Model)
	var previous string
	if hadModel {
		previous = before.input.Value()
	}
	next, cmd := w.Model.Update(msg)
	w.Model = next
	m, ok := next.(Model)
	if !ok || !m.ready || m.quitting || w.still {
		return w, cmd
	}

	if !m.viewport.AtTop() || m.viewport.Width() < 35 {
		if w.logo.frame != 0 {
			w.logo.start(0, false)
		}
		return w, cmd
	}
	value := m.input.Value()
	key, pressed := msg.(tea.KeyPressMsg)
	if !before.ready || (pressed && key.Code == tea.KeyEnter && m.output.IsEmpty()) {
		return w, tea.Batch(cmd, w.logo.start(1, true))
	}
	if value != previous {
		frame := utf8.RuneCountInString(value)
		if frame > 0 {
			frame = 1 + (frame-1)%5
		}
		return w, tea.Batch(cmd, w.logo.start(frame, false))
	}
	return w, cmd
}

func (w welcomeModel) View() tea.View {
	m, ok := w.Model.(Model)
	if !ok {
		if m, ok := w.Model.(*Model); ok && !m.ready && !m.quitting {
			return tea.NewView("")
		}
		return w.Model.View()
	}
	// Do not print a prompt-only frame before the first window dimensions.
	if !m.ready && !m.quitting {
		return tea.NewView("")
	}
	view := m.View()
	if !m.quitting && m.viewport.AtTop() && m.viewport.Width() >= 35 {
		view.Content = welcomeContent(view.Content, m.viewport.Width(), w.logo.frame)
	}
	return view
}

// Keep every output and input row intact. Only the old decorative rows
// immediately above the tagline are eligible for replacement.
func welcomeContent(content string, width, frame int) string {
	lines := strings.SplitN(content, "\n", 22)
	tag := -1
	for i, line := range lines[:min(13, len(lines))] {
		plain := strings.TrimSpace(ansi.Strip(line))
		if plain == config.AppTagline {
			tag = i
			break
		}
		if strings.Trim(plain, " `~_-=+/\\()|.,':;\"<>[]{}") != "" {
			return content
		}
	}
	if tag < 5 {
		return content
	}

	logo := strings.Split(welcomeWordmark(width, frame), "\n")
	start := (tag - len(logo)) / 2
	for i := range tag {
		lines[i] = ""
		if i >= start && i < start+len(logo) {
			lines[i] = lipgloss.PlaceHorizontal(width, lipgloss.Center, logo[i-start])
		}
	}
	lines[tag] = welcomeLine(width, config.AppTagline, "#E6EAFF")
	for i := tag + 1; i < min(tag+8, len(lines)-1); i++ {
		plain := strings.TrimSpace(ansi.Strip(lines[i]))
		switch {
		case plain == "":
			continue
		case strings.HasPrefix(plain, config.AppName+" "):
			lines[i] = welcomeLine(width, plain, "#C29AFF")
		case plain == config.AppEdition:
			lines[i] = welcomeLine(width, plain, "#A2B2CD")
		case plain == "Type help for available commands.":
			lines[i] = welcomeLine(width, plain, "#A2B2CD")
			return strings.Join(lines, "\n")
		default:
			return strings.Join(lines, "\n")
		}
	}
	return strings.Join(lines, "\n")
}

func welcomeLine(width int, text, color string) string {
	styled := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, styled)
}
