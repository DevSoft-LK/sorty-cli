# Sorty CLI — Command Reference

## Overview

Sorty CLI provides an interactive command interface for a virtual
filesystem.

The initial release does not execute operating system shell commands.

## Command Syntax

```text
command [arguments]
```

Planned parser capabilities:

- Whitespace separation.
- Quoted arguments.
- Empty argument validation.
- Invalid quote detection.
- Argument count validation.

Pipes, redirection, shell chaining and environment variable expansion
are outside the initial release scope.

## Command Status

- Prototype: implemented in the current terminal prototype.
- Planned P0: mandatory release feature.
- Planned P1: optional release feature.

## Filesystem Commands

Each session starts at `/`. Use `cd ..` to move up one level or `cd /` to return
to the root. Quote names with spaces. New folders and empty files persist
across sessions. Their parent must exist, and existing entries are never
overwritten. An empty file produces no text with `cat`.

```text
cd Projects
mkdir "My Notes"
cd "My Notes"
touch Draft.txt
pwd
ls
cat "/Downloads/Lecture Notes.pdf"
```

Use `det Downloads` or `details Downloads` to inspect a folder without changing it.
With no argument, `det` inspects the current folder. Bars and percentages show
the share of immediate files by extension. Size is the sum of their stored bytes.
Subfolders are counted separately and their contents are excluded.
Moxy displays a suggestion beside the avatar until the next command.
Only the folder report stays in history.

Run `ls` for the current folder, `ls /` for the root or `ls /Downloads` for eight demo files.
Names preserve spelling and match case-insensitively. Directories end in
a slash. File sizes reflect the stored placeholder content in bytes.
The first run creates the demo once in `%LOCALAPPDATA%\DevSoft\SortyCLI\sorty.db`
on Windows. No command reads a matching location on the host.


| Command | Usage | Description | Status |
|---|---|---|---|
| det | det [path] | Show file counts, byte size and category bars | Prototype |
| ls | ls [path] | List virtual directory entries | Prototype |
| cd | cd <path> | Change working directory | Prototype |
| pwd | pwd | Display working directory | Prototype |
| mkdir | mkdir <path> | Create virtual directory | Prototype |
| touch | touch <path> | Create virtual file | Prototype |
| cat | cat <file> | Display virtual file content | Prototype |
| tree | tree [path] | Display directory hierarchy | Planned P1 |

## Utility Commands

| Command | Usage | Description | Status |
|---|---|---|---|
| hi | hi | Greet Moxy AI and trigger a wave | Prototype |
| help | help [command] | Display command help | Prototype |
| clear | clear | Clear terminal output | Planned P0 |
| history | history | List previous commands in this session | Prototype |
| echo | echo <text> | Display text | Planned P0 |
| date | date | Display local date and time | Planned P0 |
| exit | exit | Close Sorty CLI | Prototype |
| version | version | Display application version | Prototype |
| about | about | Display application information and the virtual mode prototype notice | Prototype |

Type `hi` or `Hi` for a greeting. Use `help hi` for command details.

`history` (alias `hist`) lists up to 100 previous nonblank commands, including
failed attempts. Up recalls older commands for editing. Down returns to newer
ones and finally restores your draft and cursor. Only Enter submits a command.
`clear` and `cls` preserve recall. Exiting Sorty discards the session history.

## Organization Commands

| Command | Proposed Usage | Description | Status |
|---|---|---|---|
| scan | scan | Scan current directory | Planned P1 |
| sot (alias preview) | sot [path] | Preview category folders and filename conflicts | Prototype |
| organize | organize [--confirm\|--cancel] | Review, apply or discard the pending preview | Prototype |
| undo | undo | Restore the last successful sort once | Prototype |
| activity | activity | Display operation history | Planned P1 |

### Organization Example

Use `sot Downloads` or `preview Downloads` to see proposed moves without
changing the workspace. Omit the path to inspect the current folder.
Only direct files are grouped. Existing folders keep their spelling.
A file blocking a category folder or an occupied destination marks a conflict.
The preview creates no folders and moves no files.

Only the latest conflict-free, nonempty preview in this shell can be applied.
Use `organize` to check the pending folder or `organize --cancel` to discard it.
Changing directory or starting another preview clears the previous plan.
Confirmation is single-use. A changed source listing or a new destination
collision cancels the entire transaction. Preview again before retrying.
Confirmed moves persist in the virtual workspace.

Run `undo` from any folder to reverse the workspace's last successful sort,
even after restarting Sorty. Only one sort is remembered. Failed or cancelled
sorts leave it available. Sorts made before the undo update have no record.
If a sorted file changed or an original name is occupied, nothing moves.
Undo removes only empty folders created by that sort. If it removes your
current folder, you return to the original folder. A successful undo clears
any pending preview.

```text
Ask Moxy AI > cd downloads
Ask Moxy AI > ls
Ask Moxy AI > preview
Ask Moxy AI > organize --confirm
Ask Moxy AI > ls
Ask Moxy AI > undo
```

Organization requires a valid preview and explicit confirmation.

## Challenge Commands

| Command | Proposed Usage | Description | Status |
|---|---|---|---|
| moxyai | moxyai [message] | Ask for offline command guidance | Prototype |
| mozkit | mozkit | Inspect a pending virtual sort action by action | Prototype |
| download | download <name> | Simulate a download into /Downloads | Prototype |

Sorty's `mozkit` command adapts the action overview in
[MozKit by the Mozilla Campus Club of SLIIT](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit).
Run `sot /Downloads`, then `mozkit`. CREATE marks a new folder and MOVE
shows each proposed destination relative to the preview folder. The overview
reads the saved plan without applying it. Without a pending plan it shows a
walkthrough. Use `organize --cancel` to discard the plan or
`organize --confirm` to revalidate and apply it.

Moxy AI uses local rules and registered commands. Try `moxyai how do I sort files?`,
`moxyai undo` or `moxyai orgnize`. Asking for advice never runs the suggested command.

After a typo like `orgnize`, press Tab at the empty prompt to edit a unique
suggestion. Review any preserved arguments before pressing Enter. Esc dismisses
the correction. Tied matches are shown as choices. Tab while editing a command
tries normal prefix completion first, then close spellings.

Try `download "My Notes.pdf"` from any folder. A lavender sine wave travels
along the filled portion of the bar. Set `SORTY_REDUCE_MOTION=1` to keep
the wave still while the percentage advances. Press Esc during progress
to cancel. Only a completed simulation creates a small text placeholder
in virtual `/Downloads`. Inspect it with `cat "/Downloads/My Notes.pdf"`
or include it in `sot /Downloads`. Existing entries are never overwritten.
Use a single filename. URLs and paths are rejected. No network requests are made.

## Configuration Commands

| Command | Proposed Usage | Description | Status |
|---|---|---|---|
| theme | theme <action> | Manage terminal themes | Planned P1 |
| categories | categories | Display or manage categories | Planned P1 |
| config | config | Display or manage configuration | Planned P1 |
| reset | reset | Reset virtual filesystem with confirmation | Planned P1 |

## Built-In Aliases

Planned aliases:

| Alias | Command |
|---|---|
| org | organize |
| pv | preview |
| hist | history |
| cls | clear |
| quit | exit |
| ? | help |
| dir | ls |

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| Enter | Submit command |
| Backspace | Remove character |
| Left / Right | Move cursor |
| Home / End | Move to input boundary |
| Ctrl+C | Cancel input or operation; currently exits prototype |
| Up / Down | Recall older or newer commands |
| Ctrl+Up / Ctrl+Down | Scroll output one line |
| Tab | Complete a command, alias, help topic or virtual path |
| Ctrl+L | Clear terminal; planned |

Press Tab repeatedly to cycle through matches. For example, type `ca` and
press Tab, then type `/Dow` and press Tab, then `Lec` and Tab. The result
is `cat "/Downloads/Lecture Notes.pdf"` in a fresh workspace. Press Enter
to run it. Folder suggestions end in `/`. Paths are relative to the current
virtual folder unless they start with `/`. No match leaves the input unchanged.

## Virtual Path Rules

- `/` represents the virtual root.
- Absolute paths begin with `/`.
- Relative paths resolve against the working directory.
- Navigation above the root is prohibited.
- Operating system paths are not interpreted as real paths.

## Error Handling

Commands should provide clear errors for:

- Unknown commands.
- Missing arguments.
- Invalid arguments.
- Missing virtual entries.
- Invalid virtual paths.
- Duplicate names.
- Organization conflicts.
- Safety violations.
- Failed database operations.

## Current Prototype

Currently available:

```text
help
version
about
exit
```

All other command syntax is provisional until its implementation
and tests are completed.
