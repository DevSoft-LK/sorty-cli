# Sorty CLI — Mozilla Challenge Edition

**Everything in its place.**

Sorty is an offline Windows terminal built for the SLIIT Mozilla Custom Terminal
Challenge. Explore a virtual workspace, download a pretend file and inspect
every proposed move before sorting. Changed your mind? Type `undo`, even
after restarting the app.

## A quick tour

1. Run `ls /Downloads` to meet the eight sample files in a fresh workspace.
2. Try `download "Field Notes.pdf"`. Watch the wave fill up, then read the
   simulated file with `cat "/Downloads/Field Notes.pdf"`.
3. Ask `moxyai how do I sort files?` or mistype `orgnize` and press Tab.
   Moxy offers an editable correction. Enter is always yours.
4. Run `det /Downloads`, then `sot /Downloads`. Use `mozkit` to inspect each
   planned folder creation and file move.
5. Run `organize --confirm`, inspect `ls /Downloads`, then try `undo`.

## Running Sorty

Extract the ZIP on Windows x64. Open PowerShell in the extracted folder
and run `.\sorty.exe`. Type `help` for all 22 commands. Use Tab for
completion, Up and Down for recall, and Ctrl+Up or Ctrl+Down to scroll.
Type `exit` to quit.

## Behind the prompt

Sorty uses Go, Bubble Tea v2, Lip Gloss v2, Bubbles v2 and SQLite.
Moxy AI uses local rules to suggest commands. The app stores virtual
entries in a local database. It never sorts your personal files.
Each confirmed sort records the information needed to undo it in the
same transaction as the moves. One conflicting filename stops the whole
operation, so a failed sort cannot leave a half-organized folder.

The action overview adapts the preview-before-execution idea from
[MozKit by the Mozilla Campus Club of SLIIT](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit).

DevSoft · MIT License
