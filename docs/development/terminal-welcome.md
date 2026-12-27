# Interactive welcome screen

The full Sorty wordmark ripples from S to y at startup and after clear
or cls. Eleven 130 ms frames animate half-block strokes inside the original
five rows. After eight seconds at rest the wave repeats on the idle banner.
Typing interrupts the ripple. During rapid typing the newest
highlight appears at most once every 320 ms. Input stays responsive.
Set `SORTY_REDUCE_MOTION=1` before launch to keep the wordmark and
banner avatar still.

Moxy waves at startup and after clear or cls, then blinks or gives a
sideways thumbs-up. The shell and preview share the six poses in
internal/terminal/moxy. The banner uses colored Unicode half blocks
so it also works where Sixel reports support but shows blank images.

Allowing one column for wrapping, the banner uses 32 columns at terminal
widths of 69 or more and 24 columns at widths of 61 through 68. Both
versions use 12 rows. Narrower layouts omit the welcome avatar.

After a command, the welcome banner gives way to scrollable history.
One animated Moxy appears between the history and the live input, even
when paging through earlier results. She gives a thumbs-up for success
or information. Type `hi` for a wave. A cyan question mark flags unknown commands,
an exclamation mark flags invalid arguments or warnings, a cross flags other
errors and a check marks successful operations. Symbols bob twice when motion
is enabled and the window has room. At less than 20
rows or 27 columns the avatar becomes a single line. Below four rows
or eleven columns it disappears. NO_COLOR also hides the avatar.
The live prompt and history both use Ask Moxy AI >. Narrow layouts
shorten the live label to preserve space for typing.
Clear and cls restore the welcome banner and restart the greeting.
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
