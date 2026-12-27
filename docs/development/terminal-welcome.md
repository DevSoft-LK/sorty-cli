# Interactive welcome screen

The full Sorty wordmark runs a short color sweep after the first usable
window size and when Enter returns to an empty screen, including clear
and cls. Each letter lights up for 240 ms. During rapid typing the newest
highlight appears at most once every 320 ms. Input stays responsive.
Set `SORTY_REDUCE_MOTION=1` before launch to keep the wordmark and
banner avatar still.

Moxy waves at startup and after clear or cls, then blinks or gives a
sideways thumbs-up. The shell and preview share the six poses in
internal/terminal/moxy. The banner uses colored Unicode half blocks
so it also works where Sixel reports support but shows blank images.

Allowing one column for wrapping, the banner uses 32 columns at terminal
widths of 69 or more and 24 columns at widths of 61 through 68. Both
versions use 12 rows. Narrower layouts omit the avatar. Scrolling away
or switching to a narrow layout stops the animation.
The live prompt reads `Ask Moxy AI >` and changes accent after commands.
History keeps `sorty / >`. Narrow windows shorten the prompt to preserve editing space.
With `NO_COLOR` set, the banner omits the pixel avatar. Run `about` to check virtual mode.

The viewport stores a resting banner. The welcome model replaces that
exact prefix only while it is fully visible. Animation keeps the same
line count and leaves input, command output and scrolling to the shell.

## Manual checks

1. Run `go run ./cmd/sorty` in a Windows terminal at least 100 columns wide
   and 40 lines tall. Expect one wave sequence and one focused prompt.
2. Type `echo Hello` quickly and pause. The highlight should settle and the
   cursor should remain in the input. Press Enter and confirm the output.
3. Try an unknown command, then `about`. Check the prompt colors and the
   mode in `about`. Both `clear` and `cls` should restore one banner and one prompt.
4. Try 117 × 39, 77 × 22 and 61 × 24, then 45 and 25 columns. Return to
   100 × 40. Confirm each size preserves partially typed input.
5. Run `help` repeatedly. Check Page Up and Page Down, then exit.
