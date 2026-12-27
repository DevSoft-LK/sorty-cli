package main

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
	"image"
	"testing"
)

func TestMiniMoxy(t *testing.T) {
	src := miniMoxy()
	for i, frame := range src {
		require.Equal(t, image.Pt(32, 24), frame.Bounds().Size())
		for j := 0; j < i; j++ {
			require.False(t, bytes.Equal(frame.Pix, src[j].Pix))
		}
		for y := range 24 {
			for x := range 32 {
				if i == 4 && x >= 22 {
					require.Equal(t, src[0].NRGBAAt(x, y), frame.NRGBAAt(x, y))
				}
				if i == 2 && x < 22 {
					require.Equal(t, src[3].NRGBAAt(x, y), frame.NRGBAAt(x, y))
				}
			}
		}
	}
	m := model{src: src, width: 90, height: 25}
	m = update(m, tea.ImageSupportMsg{Protocol: tea.ImageProtocolSixel, CellWidth: 9, CellHeight: 22})
	require.Len(t, m.View().Images, 3)
	for i, p := range m.sizes {
		require.Equal(t, image.Pt(32*(i+2), 24*(i+2)), p.size)
		for pose, img := range p.frames {
			x0 := (img.Bounds().Dx() - p.size.X) / 2
			y0 := (img.Bounds().Dy()/6*6 - p.size.Y) / 2
			for y := range p.size.Y {
				for x := range p.size.X {
					if img.NRGBAAt(x+x0, y+y0) != src[pose].NRGBAAt(x/(i+2), y/(i+2)) {
						t.Fatal("pixel mismatch")
					}
				}
			}
		}
	}
	m = update(m, tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks, CellWidth: 9, CellHeight: 22})
	require.Len(t, m.View().Images, 1)
	require.Equal(t, 12, m.View().Images[0].Height)
}
func TestProtocolSelection(t *testing.T) {
	require.Equal(t, tea.ImageProtocolHalfBlocks, protocolFor("vscode", false, false))
	require.Equal(t, tea.ImageProtocolHalfBlocks, protocolFor("", false, true))
	require.Equal(t, tea.ImageProtocolSixel, protocolFor("vscode", true, false))
	require.Equal(t, tea.ImageProtocolAuto, protocolFor("", false, false))
}
