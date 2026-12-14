package shell

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7047C8")).
			Bold(true)

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A78BFA"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#22C55E"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444"))
)

type Model struct {
	input    textinput.Model
	quitting bool
}

func NewModel() Model {
	input := textinput.New()
	input.Placeholder = "Enter a command..."
	input.Prompt = accentStyle.Render("sorty [virtual] / > ")
	input.CharLimit = 256

	return Model{
		input: input,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "enter":
			command := strings.TrimSpace(m.input.Value())
			m.input.SetValue("")

			if command == "" {
				return m, nil
			}

			if command == "exit" {
				m.quitting = true
				return m, tea.Quit
			}

			output := executePrototypeCommand(command)

			return m, tea.Println(
				accentStyle.Render("sorty [virtual] / > ") +
					command + "\n" + output + "\n",
			)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	return m, cmd
}

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView(
			mutedStyle.Render("Goodbye from Sorty.") + "\n",
		)
	}

	return tea.NewView(m.input.View())
}

func executePrototypeCommand(command string) string {
	switch command {
	case "help":
		return strings.Join([]string{
			titleStyle.Render("Available prototype commands"),
			"",
			"help     Display available commands",
			"version  Display application version",
			"about    Display application information",
			"exit     Close Sorty",
		}, "\n")

	case "version":
		return config.AppName + " v" + config.AppVersion

	case "about":
		return strings.Join([]string{
			titleStyle.Render(config.AppName),
			config.AppEdition,
			config.AppTagline,
			"Developed by " + config.AppAuthor,
			successStyle.Render("Virtual filesystem mode"),
		}, "\n")

	default:
		return errorStyle.Render("Unknown command: " + command)
	}
}
