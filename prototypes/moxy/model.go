package main

import (
	"image"
	"time"

	tea "charm.land/bubbletea/v2"
)

type beat struct {
	pose int
	ms   int
}

// Both designs share rest, lift, wave out, wave in, blink and idle gesture.
var animation = [...]beat{
	{0, 350}, {1, 160}, {2, 210}, {3, 210}, {2, 210}, {3, 210}, {1, 160},
	{0, 2900}, {4, 135}, {0, 2200}, {5, 430}, {0, 2600}, {4, 130},
}

const idleStart = 7

type tick uint64

type model struct {
	src                  sheet
	sizes                [3]preview
	support              tea.ImageSupportMsg
	width, height        int
	selection            int // 0 compares all sizes
	step                 int
	serial               tick
	paused, hidden, done bool
}

func (m model) Init() tea.Cmd { return tea.RequestImageSupport }

func (m model) schedule() (tea.Model, tea.Cmd) {
	m.serial++
	if m.paused || m.hidden || m.done || m.support.Protocol == tea.ImageProtocolAuto {
		return m, nil
	}
	id := m.serial
	return m, tea.Tick(time.Duration(animation[m.step].ms)*time.Millisecond, func(time.Time) tea.Msg {
		return id
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ImageSupportMsg:
		// Bound allocations even when a terminal reports invalid cell dimensions.
		if msg.CellWidth < 1 || msg.CellHeight < 1 || msg.CellWidth > 256 || msg.CellHeight > 256 {
			msg.CellWidth, msg.CellHeight = 10, 20
		}
		if m.support == msg {
			break
		}
		m.support = msg
		b := m.src[0].Bounds().Size()
		for i, w := range []int{80, 120, 160} {
			if b.X == 32 {
				w = b.X * (i + 2)
				if msg.Protocol == tea.ImageProtocolHalfBlocks {
					m.sizes[i] = preview{size: b, cols: b.X, rows: b.Y / 2, frames: m.src}
					continue
				}
			}
			m.sizes[i] = makePreview(m.src, image.Pt(w, w*b.Y/b.X),
				msg.CellWidth, msg.CellHeight, msg.Protocol == tea.ImageProtocolSixel)
		}
		return m.schedule()
	case tick:
		if msg != m.serial || m.paused || m.hidden {
			break
		}
		m.step++
		if m.step == len(animation) {
			m.step = idleStart
		}
		return m.schedule()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.done = true
			return m, tea.Quit
		case "0", "1", "2", "3":
			m.selection = int(msg.String()[0] - '0')
		case "space", " ":
			m.paused = !m.paused
			return m.schedule()
		case "n":
			m.paused, m.hidden = true, false
			m.step = (m.step + 1) % len(animation)
			return m.schedule()
		case "r":
			m.step, m.paused, m.hidden = 0, false, false
			return m.schedule()
		case "h":
			m.hidden = !m.hidden
			return m.schedule()
		}
	}
	return m, nil
}
