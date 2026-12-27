package shell

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/terminal/output"
	"github.com/charmbracelet/x/ansi"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7047C8")).
			Bold(true)

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A78BFA"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#22C55E"))

	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444"))
)

const prompt = "Ask Moxy AI > "

type Model struct {
	correction  string
	completions []dispatcher.Completion
	matchIndex  int
	history     commandHistory
	banner      string
	input       textinput.Model
	viewport    viewport.Model
	output      *output.Buffer
	dispatcher  *dispatcher.Dispatcher

	width      int
	height     int
	ready      bool
	quitting   bool
	lastStatus command.ResultStatus
	reaction   string
	greeting   bool
	hint       string
	download   *command.Download
	progress   int
}

func NewModel(d *dispatcher.Dispatcher) Model {
	input := textinput.New()

	input.Placeholder = "Enter a command..."
	input.Prompt = accentStyle.Render(prompt)
	input.CharLimit = 256
	input.Focus()

	vp := viewport.New(
		viewport.WithWidth(80),
		viewport.WithHeight(20),
	)

	vp.SoftWrap = false
	vp.FillHeight = false
	vp.MouseWheelEnabled = false

	return Model{
		input:      input,
		viewport:   vp,
		output:     output.NewBuffer(output.DefaultMaxEntries),
		dispatcher: d,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case downloadTick:
		if m.quitting || m.download == nil || msg.job != m.download || msg.step != m.progress+1 {
			return m, nil
		}
		m.progress = msg.step
		if m.progress == downloadSteps {
			return m.finishDownload(m.download.Finish(context.Background())), nil
		}
		return m, m.nextDownloadTick()
	case tea.PasteMsg:
		m.dismissCorrection()
		m.completions = nil
		if m.download != nil {
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true

		m.resize()
		m.refreshOutput()

		return m, nil

	case tea.KeyPressMsg:
		if m.download != nil && msg.String() != "ctrl+c" {
			if msg.Code == tea.KeyEsc {
				r := command.Cancelled("Download cancelled.")
				r.Hint = "I stopped the download. No file was created."
				return m.finishDownload(r), nil
			}
			return m, nil
		}
		if msg.Code == tea.KeyTab && msg.Mod == 0 {
			if m.correction != "" && m.input.Value() == "" {
				m.input.SetValue(m.correction)
				m.input.CursorEnd()
				m.dismissCorrection()
				m.setPrompt("")
				m.viewport.GotoBottom()
				return m, nil
			}
			m.complete()
			return m, nil
		}
		m.completions = nil
		if m.correction != "" && (msg.Text != "" || msg.Code == tea.KeyUp || msg.Code == tea.KeyDown || msg.Code == tea.KeyEsc || msg.Code == tea.KeyEnter) {
			m.dismissCorrection()
		}
		switch msg.String() {
		case "up", "down":
			m.recall(msg.String() == "up")
			return m, nil

		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "pgup":
			m.viewport.PageUp()
			return m, nil

		case "pgdown":
			m.viewport.PageDown()
			return m, nil

		case "ctrl+home":
			m.viewport.GotoTop()
			return m, nil

		case "ctrl+end":
			m.viewport.GotoBottom()
			return m, nil

		case "ctrl+up":
			m.viewport.ScrollUp(1)
			return m, nil

		case "ctrl+down":
			m.viewport.ScrollDown(1)
			return m, nil

		case "enter":
			return m.executeCommand()
		}
	}

	var cmd tea.Cmd

	m.input, cmd = m.input.Update(msg)
	if m.lastStatus != "" && m.input.Value() != "" {
		m.setPrompt("")
	}

	return m, cmd
}

func (m *Model) dismissCorrection() {
	if m.correction != "" {
		m.correction, m.hint, m.reaction = "", "", ""
		m.adjustViewportHeight()
	}
}

func (m *Model) complete() {
	if len(m.completions) == 0 {
		matches := m.dispatcher.Complete(context.Background(), m.input.Value(), m.input.Position())
		for _, match := range matches {
			if len([]rune(match.Text)) <= m.input.CharLimit {
				m.completions = append(m.completions, match)
			}
		}
		m.matchIndex = 0
	}
	if len(m.completions) == 0 {
		return
	}
	match := m.completions[m.matchIndex]
	m.input.SetValue(match.Text)
	m.input.SetCursor(match.Cursor)
	m.setPrompt("")
	if len(m.completions) == 1 {
		m.completions = nil
	} else {
		m.matchIndex = (m.matchIndex + 1) % len(m.completions)
	}
}

func (m Model) executeCommand() (tea.Model, tea.Cmd) {
	rawInput := m.input.Value()

	m.input.SetValue("")

	if strings.TrimSpace(rawInput) == "" {
		m.history.reset()
		return m, nil
	}

	result := m.dispatcher.Execute(
		context.Background(),
		rawInput,
	)
	if result.Action == command.ActionHistory {
		result.Lines = m.history.lines()
	}
	m.history.record(rawInput)

	switch result.Action {

	case command.ActionExit:
		m.quitting = true
		return m, tea.Quit

	case command.ActionClear:
		m.hint = ""
		m.setPrompt("")
		m.output.Clear()

		m.refreshOutput()
		m.viewport.GotoTop()

		return m, nil
	}

	m.setPrompt(result.Status)
	m.hint = result.Hint
	if result.Correction != "" && len([]rune(result.Correction)) <= m.input.CharLimit {
		m.correction = result.Correction
		m.hint += " Press Tab to edit."
	}
	m.greeting = result.Action == command.ActionGreet
	m.reaction = reactionFor(result)
	commandLine := accentStyle.Render(prompt) + rawInput

	rendered := renderResult(result)

	m.output.Append(
		commandLine + "\n" + rendered + "\n",
	)

	m.refreshOutput()

	if result.Download != nil {
		m.download = result.Download
		m.progress = 0
		return m, m.nextDownloadTick()
	}
	return m, nil
}

func (m *Model) refreshOutput() {
	width := max(1, m.viewport.Width())

	m.banner = ""
	content := ansi.Wrap(m.output.Content(), width, "")
	if m.output.IsEmpty() {
		m.banner = renderBanner(width, m.height)
		content = m.banner + "\n"
	}

	m.viewport.SetContent(content)
	m.adjustViewportHeight()
	m.viewport.GotoBottom()
}

func (m *Model) adjustViewportHeight() {
	maxHeight := max(1, m.height-1-m.companionRows())

	contentHeight := m.viewport.TotalLineCount()

	viewportHeight := min(
		contentHeight,
		maxHeight,
	)

	m.viewport.SetHeight(
		max(1, viewportHeight),
	)
}

func (m *Model) resize() {
	viewportWidth := max(1, m.width-1)

	m.viewport.SetWidth(viewportWidth)
	m.setPrompt(m.lastStatus)

	inputWidth := max(
		1,
		viewportWidth-lipgloss.Width(m.input.Prompt)-1,
	)

	m.input.SetWidth(inputWidth)
}

func (m Model) View() tea.View {
	return m.viewWithPose(moxyRest)
}

func (m Model) viewWithPose(pose moxyPose) tea.View {
	var content string

	switch {
	case m.quitting:
		content = mutedStyle.Render(
			"Goodbye from Sorty.",
		)

	case !m.ready:
		content = mutedStyle.Render(
			"Initializing Sorty...",
		)

	default:
		line := m.input.View()
		if m.download != nil {
			line = m.downloadBar()
		}
		content = m.viewport.View() + "\n" + m.companion(pose) + line
	}

	view := tea.NewView(content)

	view.AltScreen = true
	view.WindowTitle = "Sorty CLI"

	return view
}

func renderResult(result command.Result) string {
	if result.Action == command.ActionMozKit {
		return renderMozKit(result)
	}
	var lines []string

	if result.Message != "" {
		switch result.Status {

		case command.StatusSuccess:
			lines = append(
				lines,
				successStyle.Render(result.Message),
			)

		case command.StatusWarning:
			lines = append(
				lines,
				warningStyle.Render(result.Message),
			)

		case command.StatusError:
			lines = append(
				lines,
				errorStyle.Render(result.Message),
			)

		case command.StatusCancelled:
			lines = append(
				lines,
				mutedStyle.Render(result.Message),
			)

		default:
			lines = append(lines, result.Message)
		}
	}

	if d := result.Details; d != nil {
		lines = append(lines, "", fmt.Sprintf("Files %d   Folders %d   Size %d B", d.Files, d.Folders, d.Bytes))
		for _, group := range d.Groups {
			fraction := float64(group.Count) / float64(d.Files)
			const width = 12
			filled := max(1, int(fraction*width+0.5))
			bar := welcomeText(strings.Repeat("∼", filled), "#C4BFFF") +
				welcomeText(strings.Repeat("─", width-filled), "#8444CC")
			lines = append(lines, "", fmt.Sprintf("%-10s %s %3d %5.1f%%", group.Name, bar, group.Count, 100*fraction))
		}
	}
	lines = append(lines, result.Lines...)

	return strings.Join(lines, "\n")
}
