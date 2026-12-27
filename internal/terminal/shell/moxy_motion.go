package shell

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

type moxyPose uint8

const (
	moxyRest moxyPose = iota
	moxyLift
	moxyWaveOut
	moxyWaveIn
	moxyBlink
	moxyThumb
	moxyBob // resting avatar with raised reaction symbol
)

type moxyFrame struct {
	pose moxyPose
	hold time.Duration
}

// Schedule only changes of pose. Idle holds can last several seconds.
var moxyGreeting = [...]moxyFrame{
	{moxyRest, 200 * time.Millisecond}, {moxyLift, 150 * time.Millisecond},
	{moxyWaveOut, 200 * time.Millisecond}, {moxyWaveIn, 200 * time.Millisecond},
	{moxyWaveOut, 200 * time.Millisecond}, {moxyWaveIn, 200 * time.Millisecond},
	{moxyLift, 150 * time.Millisecond},
}

var moxyIdle = [...]moxyFrame{
	{moxyRest, 3200 * time.Millisecond}, {moxyBlink, 125 * time.Millisecond},
	{moxyRest, 2200 * time.Millisecond}, {moxyThumb, 400 * time.Millisecond},
	{moxyRest, 2800 * time.Millisecond}, {moxyBlink, 125 * time.Millisecond},
}

type moxyTick uint64

type moxyMotion struct {
	serial moxyTick
	frames []moxyFrame
}

func (m moxyMotion) pose() moxyPose {
	if len(m.frames) == 0 {
		return moxyRest
	}
	return m.frames[0].pose
}

func (m *moxyMotion) play(frames []moxyFrame) tea.Cmd {
	m.frames = frames
	m.serial++
	if len(frames) == 0 {
		return nil
	}
	tick := m.serial
	return tea.Tick(frames[0].hold, func(time.Time) tea.Msg { return tick })
}

func (m *moxyMotion) advance(tick moxyTick) tea.Cmd {
	if tick != m.serial || len(m.frames) == 0 {
		return nil
	}
	if len(m.frames) == 1 {
		return m.play(moxyIdle[:])
	}
	return m.play(m.frames[1:])
}
