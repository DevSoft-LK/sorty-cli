package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

const (
	studioPath = "internal/terminal/shell/moxy/studio.txt"
	studioW    = 80
	studioH    = 68
	poses      = 6
)

type sheet [poses]*image.NRGBA

// The prototype reads Sorty's existing Studio sheet. No production imports or duplicate artwork.
func decodeSheet(data []byte) (sheet, error) {
	const keys = "123456789ABCDEFgWx"
	colors := [...]uint32{
		0x151028, 0x382056, 0x543093, 0x7047C8, 0x9255DF, 0xB58BFF,
		0xDBB7FF, 0xEF9CCE, 0xFFCFDF, 0xFFE6E5, 0xFF88A9, 0xFF6896,
		0x343150, 0x666184, 0xAAA6CE, 0x77C8FA, 0xFFF1CA, 0xCC759F,
	}
	frames := strings.Split(strings.TrimRight(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), "\n\n")
	if len(frames) != poses {
		return sheet{}, fmt.Errorf("expected %d poses, got %d", poses, len(frames))
	}
	var result sheet
	for i, frame := range frames {
		rows := strings.Split(frame, "\n")
		if len(rows) != studioH {
			return sheet{}, fmt.Errorf("pose %d has %d rows", i+1, len(rows))
		}
		img := image.NewNRGBA(image.Rect(0, 0, studioW, studioH))
		for y, row := range rows {
			if len(row) != studioW {
				return sheet{}, fmt.Errorf("pose %d row %d has width %d", i+1, y+1, len(row))
			}
			for x := 0; x < studioW; x++ {
				if row[x] == '.' {
					continue
				}
				index := strings.IndexByte(keys, row[x])
				if index < 0 {
					return sheet{}, fmt.Errorf("unknown pixel %q in pose %d at (%d, %d)", row[x], i+1, x, y)
				}
				c := colors[index]
				img.SetNRGBA(x, y, color.NRGBA{R: byte(c >> 16), G: byte(c >> 8), B: byte(c), A: 255})
			}
		}
		result[i] = img
	}
	return result, nil
}

type preview struct {
	size       image.Point // Requested pixels, excluding transparent cell padding.
	cols, rows int
	frames     sheet
}

func ceil(n, d int) int { return (n + d - 1) / d }

// Bubble Tea fits an image to whole cells and Sixel sends complete six-row
// bands. Align the transparent canvas to the cells, keeping the sprite itself
// at the target size and any incomplete band below the last artwork pixel.
func makePreview(src sheet, size image.Point, cw, ch int, sixel bool) preview {
	h := size.Y
	if sixel {
		h = ceil(h, 6) * 6
	}
	p := preview{size: size, cols: ceil(size.X, cw), rows: ceil(h, ch)}
	canvas := image.Rect(0, 0, p.cols*cw, p.rows*ch)
	useH := canvas.Dy()
	if sixel {
		useH -= useH % 6
	}
	x0, y0 := (canvas.Dx()-size.X)/2, (useH-size.Y)/2
	for i, frame := range src {
		dst := image.NewNRGBA(canvas)
		// Sample pixel centers so 1x, 1.5x and 2x keep the original palette.
		for y := range size.Y {
			sy := (2*y + 1) * frame.Bounds().Dy() / (2 * size.Y)
			for x := range size.X {
				sx := (2*x + 1) * frame.Bounds().Dx() / (2 * size.X)
				dst.SetNRGBA(x0+x, y0+y, frame.NRGBAAt(sx, sy))
			}
		}
		p.frames[i] = dst
	}
	return p
}
