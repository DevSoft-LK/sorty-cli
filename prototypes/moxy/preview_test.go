package main

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func studio(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", studioPath))
	require.NoError(t, err)
	return data
}

func TestStudioSheet(t *testing.T) {
	data := bytes.ReplaceAll(studio(t), []byte("\r\n"), []byte("\n"))
	src, err := decodeSheet(bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n")))
	require.NoError(t, err)
	for i, frame := range src {
		require.Equal(t, image.Rect(0, 0, 80, 68), frame.Bounds())
		for j := 0; j < i; j++ {
			require.False(t, bytes.Equal(frame.Pix, src[j].Pix))
		}
	}
	for _, invalid := range [][]byte{nil, data[1:], bytes.Replace(data, []byte("."), []byte("?"), 1),
		data[bytes.IndexByte(data, '\n')+1:]} {
		_, err := decodeSheet(invalid)
		require.Error(t, err)
	}
}

func TestExactSixelArtwork(t *testing.T) {
	src, err := decodeSheet(studio(t))
	require.NoError(t, err)
	// Mark the first and last pixels to catch any cropping in transparent margins.
	marker := color.NRGBA{R: 255, A: 255}
	src[0].SetNRGBA(0, 0, marker)
	src[0].SetNRGBA(79, 67, marker)
	for _, cell := range []image.Point{{X: 9, Y: 22}, {X: 10, Y: 20}, {X: 8, Y: 16}, {X: 11, Y: 17}} {
		for _, size := range []image.Point{{X: 80, Y: 68}, {X: 120, Y: 102}, {X: 160, Y: 136}} {
			p := makePreview(src, size, cell.X, cell.Y, true)
			limit := p.rows * cell.Y / 6 * 6
			for i, frame := range p.frames {
				require.Equal(t, image.Pt(p.cols*cell.X, p.rows*cell.Y), frame.Bounds().Size())
				x0 := (frame.Bounds().Dx() - size.X) / 2
				y0 := (limit - size.Y) / 2
				require.GreaterOrEqual(t, y0, 0)
				if i == 0 {
					require.Equal(t, marker, frame.NRGBAAt(x0, y0))
					require.Equal(t, marker, frame.NRGBAAt(x0+size.X-1, y0+size.Y-1))
				}
				for y := range frame.Bounds().Dy() {
					for x := range frame.Bounds().Dx() {
						var want color.NRGBA
						if x >= x0 && x < x0+size.X && y >= y0 && y < y0+size.Y {
							want = src[i].NRGBAAt(((x-x0)*2+1)*40/size.X, ((y-y0)*2+1)*34/size.Y)
						}
						if frame.NRGBAAt(x, y) != want {
							t.Fatalf("pose %d, size %v, cell %v, pixel (%d,%d)", i, size, cell, x, y)
						}
					}
				}
			}
		}
	}
}

func update(m model, msg tea.Msg) model {
	next, _ := m.Update(msg)
	return next.(model)
}

func key(m model, name string) model {
	return update(m, tea.KeyPressMsg{Code: rune(name[0]), Text: name})
}

func TestControlsAndLayout(t *testing.T) {
	src, err := decodeSheet(studio(t))
	require.NoError(t, err)
	m := model{src: src}
	require.NotNil(t, m.Init())
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 25})
	require.Empty(t, m.View().Images)
	m = update(m, tea.ImageSupportMsg{Protocol: tea.ImageProtocolSixel, CellWidth: 9, CellHeight: 22})
	v := m.View()
	require.Len(t, v.Images, 3)
	require.False(t, v.AltScreen)
	require.Contains(t, ansi.Strip(v.Content), "Sixel")
	for i, label := range []string{"80x68", "120x102", "160x136"} {
		solo := key(m, string(rune('1'+i))).View()
		require.Len(t, solo.Images, 1)
		require.Contains(t, ansi.Strip(solo.Content), label)
		require.Same(t, v.Images[i].Image, solo.Images[0].Image)
		require.Equal(t, lipgloss.Height(v.Content), lipgloss.Height(solo.Content))
	}
	require.Len(t, key(key(m, "1"), "0").View().Images, 3)
	old := m.serial
	m = update(m, old)
	require.Equal(t, 1, m.step)
	require.Equal(t, 1, update(m, old).step)
	m = key(m, " ")
	require.True(t, m.paused)
	require.Equal(t, m.step, update(m, m.serial).step)
	m = key(m, "n")
	require.Equal(t, 2, m.step)
	require.True(t, m.paused)
	m = key(m, "h")
	require.Empty(t, m.View().Images)
	m = key(m, "r")
	require.False(t, m.paused)
	require.False(t, m.hidden)
	for range len(animation) {
		m = update(m, m.serial)
		for i, img := range m.View().Images {
			require.Equal(t, v.Images[i].X, img.X)
			require.Equal(t, v.Images[i].Y, img.Y)
		}
	}
	require.Equal(t, idleStart, m.step)
	for _, protocol := range []tea.ImageProtocol{tea.ImageProtocolSixel, tea.ImageProtocolHalfBlocks} {
		m = update(m, tea.ImageSupportMsg{Protocol: protocol, CellWidth: 9, CellHeight: 22})
		if protocol == tea.ImageProtocolHalfBlocks {
			require.Contains(t, ansi.Strip(m.View().Content), "Text fallback")
		}
		for _, w := range []int{10, 21, 33, 64, 65, 72, 80, 120} {
			for _, h := range []int{3, 15, 24} {
				m = update(m, tea.WindowSizeMsg{Width: w, Height: h})
				v := m.View()
				require.LessOrEqual(t, lipgloss.Height(v.Content), h)
				for _, line := range strings.Split(v.Content, "\n") {
					require.Less(t, lipgloss.Width(line), w)
				}
				end := 0
				for _, img := range v.Images {
					require.GreaterOrEqual(t, img.X, end)
					require.Less(t, img.X+img.Width, w)
					require.Less(t, img.Y+img.Height, lipgloss.Height(v.Content))
					end = img.X + img.Width
				}
			}
		}
	}
	require.Empty(t, key(m, "q").View().Images)
}
