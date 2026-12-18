# Interactive welcome screen

The full Sorty wordmark runs a short color sweep after the first usable
window size and when Enter returns to an empty screen, including clear
and cls. Each letter lights up for 240 ms. During rapid typing the newest
highlight appears at most once every 320 ms. Input stays responsive.
Set SORTY_REDUCE_MOTION=1 before launch to keep the wordmark still.

The full banner includes a static lavender MoxyAI avatar with a blue headset
when at least 52 content columns are available. The avatar uses the same
five rows as the wordmark. Compact layouts omit it.

The welcome model decorates the existing shell view. It keeps the original
line count and delegates command processing, output, wrapping and scrolling
to the shell. When the original ASCII art above the tagline is absent,
unrecognized or scrolled away, the standard layout remains in place.

## Manual checks

1. Run `go run ./cmd/sorty` in a Windows terminal at least 100 columns wide
   and 40 lines tall. Expect one banner with a single focused prompt below.
2. Type `echo Hello` quickly and pause. The highlight should settle and the
   cursor should remain in the input. Press Enter and confirm the output.
3. Try `clear` and `cls`. Each should restore one banner and one prompt.
4. Resize to 45 and 25 columns, then back to 100. Confirm the compact and
   minimal layouts still work and preserve partially typed input.
5. Run `help` repeatedly. Check Page Up and Page Down, then exit.
