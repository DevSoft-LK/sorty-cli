# Sorty CLI

**Everything in its place.**

Sorty is an offline terminal and file organizer by DevSoft. Explore a virtual
workspace, preview how files will be grouped, and undo your last sort.

![Version](https://img.shields.io/badge/version-0.1.0-7047C8?style=for-the-badge&logo=semanticrelease&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge&logo=opensourceinitiative&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Windows-blue?style=for-the-badge&logo=windows&logoColor=white)
![Status](https://img.shields.io/badge/status-in_development-orange?style=for-the-badge&logo=git&logoColor=white)

## Application preview

![Sorty CLI Terminal Preview](assets/sorty-demo.gif)

[Watch the full demo (MP4, 1 min 13 sec)](docs/screenrecords/sorty-terminal-preview.mp4) · [View the terminal screenshot](docs/screenshots/sorty-terminal-preview.png)

The demo replays a Sorty session with chapter titles. Follow Moxy AI from a
simulated download through a sort preview, confirmation, and undo.

## Mozilla Challenge Edition

Sorty CLI v0.1.0 was built for the SLIIT Mozilla Campus Club's
[Custom Terminal Challenge](https://itch.io/jam/custom-terminal-monthly-themed-challenge-sliitmozilla).
This edition works exclusively with virtual files. You can try every command
without moving personal files.

### Run on Windows

Extract the entire `Sorty-CLI-v0.1.0-windows-amd64.zip` archive. Open PowerShell
in the extracted folder using Windows Terminal and run `.\sorty.exe`.
The packaged app runs offline without Go. For less animation, set
`$env:SORTY_REDUCE_MOTION = "1"` before launching.

### Try your first sort

Start in a fresh workspace. Enter each command separately at the **Ask Moxy AI**
prompt. Wait for the simulated download to finish before reading the file.

```text
download "Field Notes.pdf"
cat "/Downloads/Field Notes.pdf"
det /Downloads
sot /Downloads
mozkit
```

`det` shows the file mix. `sot` prepares a plan. The `mozkit` command lets you
inspect each proposed folder and move before anything changes.

To discard the plan, run `organize --cancel`. To apply it, check the result,
and then restore the original layout, run these commands in order.

```text
organize --confirm
ls /Downloads
undo
```

Undo reverses the sort only. The downloaded file remains in `/Downloads`.
Choose a new filename if you repeat the walkthrough.

## Command guide

| Try this | What it does |
| --- | --- |
| `help`, `about`, `version`, `exit` | Explore commands, check the edition and version, or quit |
| `pwd`, `ls /`, `cd /Downloads` | Find your location and navigate virtual folders |
| `mkdir Demo`, `touch Demo/notes.txt`, `cat Demo/notes.txt` | Create a folder and an empty file, then read it. An empty file prints no text |
| `download "Field Notes.pdf"` | Create a sample text file with animated progress. Press **Esc** to cancel |
| `hi`, `moxyai how do I sort files?` | Greet Moxy AI and ask for offline guidance |
| `det`, `sot`, `mozkit`, `organize`, `undo` | Inspect a folder, preview moves, review the plan, confirm or cancel, and undo the last sort |
| `history`, `clear`, `echo Hello Mozilla`, `date` | Review the session, clear the display, print text, or show local time |

Use **↑** and **↓** to recall commands and **Ctrl+↑** and **Ctrl+↓** to scroll.
Press **Tab** to complete a command or virtual path. Try entering `orgnize`,
then press **Tab** at the empty prompt to edit Moxy's suggestion.
Press **Enter** to run it.

See the [command reference](docs/commands/reference.md) for arguments, aliases, and examples.

## Development status

The Windows x64 release candidate includes a persistent virtual filesystem,
extension-based sorting, animated downloads, and a responsive terminal with
an animated Moxy AI avatar. Moxy uses local rules to suggest commands and
explain conflicts. See the [roadmap](ROADMAP.md) for future work.

## Privacy and safety

- Sorty runs without accounts, telemetry, cloud services, or external AI. Downloads are simulations and make no network requests.
- Virtual paths use `/`. Sorty does not execute operating system shell commands.
- On Windows, Sorty stores virtual entries and the latest sort journal in `%LOCALAPPDATA%\DevSoft\SortyCLI\sorty.db`. Command history ends when you exit.
- Confirmation rechecks the plan. A changed listing or a destination collision cancels the transaction. Existing files are never overwritten.
- Only the last successful sort can be undone, even after restarting Sorty.

## Technology stack

Sorty uses Go, Bubble Tea v2 for terminal interaction, Bubbles v2 for input
and scrolling, Lip Gloss v2 for styling, SQLite for persistence, and Testify
for tests.

## Build from source

Install Git and Go 1.27.5 or later. In PowerShell, clone the repository,
download dependencies, and launch the CLI.

```powershell
git clone https://github.com/DevSoft-LK/sorty-cli.git
cd sorty-cli
go mod download
go run ./cmd/sorty
```

After exiting Sorty, run the checks and build a Windows executable from the
repository root on Windows x64.

```powershell
$env:CGO_ENABLED = "0"
go test ./... -count=1
go vet ./...
go build -trimpath -buildvcs=false -o bin/sorty.exe ./cmd/sorty
```

To embed the [Windows icon](assets/Sorty-CLI.ico) and generate the x64 ZIP
and checksum in `dist`, run `.\scripts\package-windows.ps1`. A plain Go build
skips the icon step.

## Documentation

- [Development setup](docs/development/setup.md) · [Architecture](docs/architecture/overview.md) · [Design decisions](docs/decisions/decisions.md)
- [Security policy](SECURITY.md) · [Changelog](CHANGELOG.md) · [Release audit](docs/release/audit.md)

## Contributing

Contributions are welcome. Review the development setup and roadmap before
proposing a change. Include a reproducible example for bug reports and tests
for changes to command behavior.

## Acknowledgements

The `mozkit` command adapts the preview-before-execution workflow from
[MozKit by the Mozilla Campus Club of SLIIT](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit).
Thanks to the SLIIT Mozilla Campus Club and the Charm, Go, and SQLite communities.

Sorty CLI is an independent DevSoft project.

## License

Copyright © 2026 DevSoft. Released under the [MIT License](LICENSE).
