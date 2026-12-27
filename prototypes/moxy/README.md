# MoxyAI native graphics preview

Run `go run ./prototypes/moxy` from the SortyCLI repository root in Windows Terminal. The default is a 32 by 24 pixel headset with one waving hand. Use `go run ./prototypes/moxy -studio` for the original design. The preview detects graphics support and uses the project's Bubble Tea v2 image renderer. It has no dependency on Sorty's command handlers, database or shell.

VS Code defaults to one animated Unicode avatar. For blank graphics in any terminal use `go run ./prototypes/moxy -blocks`. Use a panel at least 33 columns wide and 13 rows high. Size comparison requires native graphics.

A **Sixel** heading indicates that Bubble Tea selected Sixel. **Text fallback** means the previews are Unicode approximations. Only on a known Sixel terminal, try `go run ./prototypes/moxy -sixel` to diagnose detection. A forced heading alone does not confirm support.

* **0** compares all three sizes. On narrow windows comparison shows the medium sprite until the full row fits.
* **1**, **2**, **3** isolate 80×68, 120×102 and 160×136 pixels.
* **Space** toggles playback. **N** pauses and advances one frame. **R** replays the wave.
* **H** hides or restores the images. **Q** exits. Set `SORTY_REDUCE_MOTION=1` for a paused start.

The dimensions describe the original sprite canvas, including transparent margins. Nearest-neighbor sampling preserves the palette. The extra cell padding allows the renderer to discard a partial six-pixel band without cropping the artwork.

## Before integration

Run `go test ./prototypes/moxy -count=1 -cover` and `go vet ./prototypes/moxy`. In Windows Terminal, check each size with a wave, blink and thumbs-up. Pause and step to check edges. Resize, hide and restore the images, then quit. Check for leftover pixels, clipped tentacles, flicker, unwanted scrolling and a shifted or missing shell cursor. Record the active protocol, cell dimensions and any defects. Unit tests alone do not confirm the terminal display.
