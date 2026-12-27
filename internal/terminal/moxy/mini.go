package moxy

import (
	"image"
	"image/color"
)

// A 22-pixel headset and a separate ten-pixel gesture lane.
func Mini() [6]*image.NRGBA {
	palette := map[rune]color.NRGBA{
		'p': {112, 59, 198, 255}, 'v': {165, 105, 249, 255}, 'l': {214, 173, 255, 255},
		'c': {83, 228, 242, 255}, 'b': {50, 151, 203, 255}, 'w': {220, 255, 252, 255},
		'k': {19, 16, 42, 255}, 'd': {54, 38, 91, 255}, 'r': {255, 143, 198, 255},
	}
	head := []string{
		".........vvvv.........",
		"........vllllv........",
		".....ppppvvvppppp.....",
		"...pvlllllllllllvvp...",
		"..pvvvvvvvvvvvvvvvvp..",
		"..vcccccccvvcccccccv..",
		".vccwwccccccccwwccccv.",
		".vckkkkkkcccckkkkkkcv.",
		".cckkkkkkkcckkkkkkkcc.",
		".cckkkkkkkcckkkkkkkcc.",
		"vcckkkkkkkcckkkkkkkccv",
		"lcckkkkkkkcckkkkkkkccl",
		"lvckkkkkkcccckkkkkkcvl",
		"vvccccccccbbccccccccvv",
		"pvbbbbbbbbkkbbbbbbbbvp",
		"ppvkkrrkkkkkkkkrrkkvpp",
		".pvkkkkkkkddkkkkkkkvp.",
		"..pkkkkkkkcckkkkkkbp..",
		"..pvkkkkkkkkkkkkkbbp..",
		"...pvvkkkkkkkddbbbv...",
		"....ppvvvvvvvccvvp....",
		"......pppppppppp......",
	}
	eyes := []string{"wwc", "wcc", "ccc", "ccc", "bbb"}
	hand := []string{"..w.w...", "w.c.c.w.", "c.c.c.c.", "ccccccc.", "cccccccw", ".ccccccw", ".bccccb.", "..bbbb..", "..lvvp.."}
	fist := []string{".wwwww.", "wcccccc", "ccccbcc", "bcccccb", ".bbbbb.", "..lvvp."}
	// Side view: the cuff enters from the left and curled fingers face right.
	thumb := []string{
		".ww......",
		".wcc.....",
		"..cc.....",
		".wccwwww.",
		"lvccccccc",
		"vvcccbbb.",
		"vvcccccc.",
		"ppcccbb..",
		"..bcccc..",
		"...bbb...",
	}
	var out [6]*image.NRGBA
	for pose := range out {
		img := image.NewNRGBA(image.Rect(0, 0, 32, 24))
		stamp := func(x, y int, row string) {
			for dx, k := range row {
				if k != '.' {
					img.SetNRGBA(x+dx, y, palette[k])
				}
			}
		}
		for y, row := range head {
			stamp(0, 1+y, row)
		}
		for _, x := range []int{5, 14} {
			if pose == 4 {
				stamp(x-1, 12, "bwwwb")
				continue
			}
			for y, row := range eyes {
				stamp(x, 9+y, row)
			}
		}
		if pose >= 1 && pose <= 3 {
			stamp(9, 17, "ckkc")
			stamp(9, 18, "kcck")
		}
		// Keep the cuff fixed while the fingers sweep across the top.
		palm, y, lean := hand, 7, 0
		switch pose {
		case 0, 4:
			palm, y = fist, 16
		case 2:
			lean, y = 1, 6
		case 3:
			lean, y = -1, 6
		case 5:
			palm, y = thumb, 10
		}
		for i, row := range palm {
			stamp(23+lean*((10-i)/5), y+i, row)
		}
		out[pose] = img
	}
	return out
}
