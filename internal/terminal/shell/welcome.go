package shell

import (
	"os"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// welcomeModel decorates the inline view only. The shell owns focus, commands,
// output, cursor positioning and scrolling.
type welcomeModel struct {
	tea.Model
	logo  logoMotion
	moxy  moxyMotion
	still bool
}

func newWelcomeModel(model tea.Model) welcomeModel {
	plain := os.Getenv("NO_COLOR") != ""
	return welcomeModel{
		Model: model,
		still: os.Getenv("SORTY_REDUCE_MOTION") == "1" || plain,
	}
}

func (w welcomeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if tick, ok := msg.(moxyTick); ok {
		cmd := w.moxy.advance(tick)
		return w, cmd
	}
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
	if ok && m.ready && !m.quitting && !w.still && m.companionRows() > 0 {
		if w.logo.frame != 0 || w.logo.waiting {
			w.logo.start(0, false)
		}
		key, pressed := msg.(tea.KeyPressMsg)
		finished := before.download != nil && m.download == nil
		if finished || (pressed && key.Code == tea.KeyEnter && strings.TrimSpace(previous) != "") {
			var frames []moxyFrame
			switch {
			case m.download != nil:
				frames = []moxyFrame{{moxyLift, 800 * time.Millisecond}, {moxyBlink, 125 * time.Millisecond}, {moxyLift, 1800 * time.Millisecond}}
			case finished && m.lastStatus == command.StatusCancelled:
				frames = []moxyFrame{{moxyBlink, 125 * time.Millisecond}, {moxyRest, 500 * time.Millisecond}}
			case m.greeting:
				frames = moxyGreeting[:]
			case m.reaction != "":
				const hold = 260 * time.Millisecond
				frames = []moxyFrame{{moxyRest, hold}, {moxyBob, hold}, {moxyRest, hold}, {moxyBob, hold}, {moxyRest, hold}}
				if m.lastStatus == command.StatusSuccess {
					frames[0].pose = moxyThumb
					frames[2].pose = moxyThumb
				}
			default:
				frames = []moxyFrame{{moxyThumb, 900 * time.Millisecond}}
			}
			cmd = tea.Batch(cmd, w.moxy.play(frames))
		} else if len(w.moxy.frames) == 0 {
			cmd = tea.Batch(cmd, w.moxy.play(moxyIdle[:]))
		}
		return w, cmd
	}
	if !ok || !m.ready || m.quitting || w.still ||
		!m.output.IsEmpty() || !m.viewport.AtTop() || m.viewport.Width() < fullBannerWidth {
		if len(w.moxy.frames) != 0 {
			w.moxy.play(nil)
		}
		if w.logo.frame != 0 || w.logo.waiting {
			w.logo.start(0, false)
		}
		return w, cmd
	}
	value := m.input.Value()
	key, pressed := msg.(tea.KeyPressMsg)
	if !before.ready || (pressed && key.Code == tea.KeyEnter && m.output.IsEmpty()) {
		if !before.ready || strings.TrimSpace(previous) != "" {
			cmd = tea.Batch(cmd, w.moxy.play(moxyGreeting[:]))
		}
		cmd = tea.Batch(cmd, w.logo.start(1, true))
		return w, cmd
	}
	if len(w.moxy.frames) == 0 {
		cmd = tea.Batch(cmd, w.moxy.play(moxyIdle[:]))
	}
	if value != previous {
		frame := utf8.RuneCountInString(value)
		if frame > 0 {
			frame = 1 + (frame-1)%5
		}
		cmd = tea.Batch(cmd, w.logo.start(frame, false))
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
	if !m.output.IsEmpty() {
		pose := w.moxy.pose()
		if pose == moxyThumb && m.lastStatus == command.StatusError {
			pose = moxyRest
		}
		return m.viewWithPose(pose)
	}
	view := m.View()
	if !m.quitting && m.viewport.AtTop() && m.viewport.Width() >= fullBannerWidth &&
		(w.logo.frame != 0 || w.moxy.pose() != moxyRest) {
		view.Content = w.welcomeContent(view.Content, m)
	}
	return view
}

// Only replace the banner that the shell put in the viewport. Never scan
// user output for a tagline or modify the input, scroll offset or history.
func (w welcomeModel) welcomeContent(content string, m Model) string {
	tail, ok := strings.CutPrefix(content, m.banner+"\n")
	if !ok {
		return content
	}
	mark := animatedWordmark(w.logo.frame, !w.logo.typing)
	return bannerWithMark(m.viewport.Width(), w.moxy.pose(), mark) + "\n" + tail
}
