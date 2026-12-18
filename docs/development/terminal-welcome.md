# Interactive welcome screen

The full Sorty wordmark runs a short color sweep after the first usable
window size and when Enter returns to an empty screen, including clear
and cls. Each letter lights up for 240 ms. During rapid typing the newest
highlight appears at most once every 320 ms. Input stays responsive.
Set `SORTY_REDUCE_MOTION=1` before launch to keep the wordmark and
banner avatar still.

Moxy waves at startup and after `clear` or `cls`, then blinks or curls
a tentacle occasionally. Each pose schedules one tick. Scrolling away
or shrinking the banner below its minimum width stops the animation
and invalidates pending ticks.

The banner picks the largest sprite that fits. Dimensions below include
the terminal column reserved for wrapping. Each Unicode half-block cell
displays two vertical pixels.

| Terminal size | Moxy pixels | Sprite rows |
| --- | --- | --- |
| At least 119 columns and 44 rows | 80 × 68 | 34 |
| At least 79 columns and 22 rows | 40 × 34 | 17 |
| Otherwise, at least 61 columns | 20 × 14 | 7 |
| Fewer than 61 columns | Hidden | 0 |

The two larger layouts place the tagline and help beside Moxy. Their
indexed pixel grids live in `internal/terminal/shell/moxy`. Each sheet
contains six poses in `moxyPose` order, separated by blank lines. A dot
marks a transparent pixel. The Studio sheet uses original animation
frames and the detail sheet has hand-adjusted facial features. Go embeds
the sheets at build time and renders each size once on first use.

At 24 content columns or more, the live `sorty / >` prompt has a small
Moxy face. It reacts to the command result and resets when you type.
Command history omits the face. Narrow layouts drop it first, then
shorten the prompt to preserve editing space. With `NO_COLOR` set to a
nonempty value, the banner omits the pixel avatar and the prompt uses a
static ASCII face. Run `about` to check virtual mode.

The viewport stores a resting banner. The welcome model replaces that
exact prefix only while it is fully visible. Animation keeps the same
line count and leaves input, command output and scrolling to the shell.

## Manual checks

1. Run `go run ./cmd/sorty` in a Windows terminal at least 100 columns wide
   and 40 lines tall. Expect one wave sequence and one focused prompt.
2. Type `echo Hello` quickly and pause. The highlight should settle and the
   cursor should remain in the input. Press Enter and confirm the output.
3. Try an unknown command, then `about`. Check the two expressions and the
   mode in `about`. Both `clear` and `cls` should restore one banner and one prompt.
4. Try 120 × 45, 80 × 24 and 70 × 24, then 45 and 25 columns. Return to
   100 × 40. Confirm each size preserves partially typed input.
5. Run `help` repeatedly. Check Page Up and Page Down, then exit.
