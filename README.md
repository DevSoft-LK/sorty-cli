# Sorty CLI

**Everything in its place.**

A modern, offline-first, interactive terminal and file organizer
developed by DevSoft.

![Version](https://img.shields.io/badge/version-0.1.0-7047C8?style=for-the-badge&logo=semanticrelease&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge&logo=opensourceinitiative&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Windows-blue?style=for-the-badge&logo=windows&logoColor=white)
![Status](https://img.shields.io/badge/status-in_development-orange?style=for-the-badge&logo=git&logoColor=white)

## Overview

Sorty CLI combines an interactive terminal experience with intelligent,
rule-based file organization.

The initial release uses a persistent virtual filesystem, allowing users
to explore terminal commands and file organization without modifying
their personal files.

Sorty CLI is designed to be:

- Free forever
- Open-source
- Offline-first
- Privacy-focused
- Lightweight
- Safe by design
- Beginner-friendly

## Application Preview

![Sorty CLI Terminal Preview](docs/screenrecords/sorty-terminal-preview.mp4)

*Sorty CLI — Mozilla Challenge Edition. Initial interactive terminal prototype featuring the DevSoft Purple color palette.*

## Mozilla Challenge Edition

Sorty CLI v0.1.0 is a candidate for the SLIIT Mozilla Campus Club
[Custom Terminal Challenge](https://itch.io/jam/custom-terminal-monthly-themed-challenge-sliitmozilla) in December 2026.

### Run the Windows build

Extract the entire Windows x64 ZIP. Open PowerShell in that folder and run
`./sorty.exe`. The packaged executable works offline without Go. Use a
Unicode terminal. Set `$env:SORTY_REDUCE_MOTION="1"` before launch for less motion.

### Two-minute demo

Enter one command at a time. Wait for the simulated download to finish.

```text
help
ls /
mkdir Demo
touch Demo/notes.txt
cat Demo/notes.txt
echo Hello Mozilla
date
download "Field Notes.pdf"
cat "/Downloads/Field Notes.pdf"
moxyai how do I sort files?
det /Downloads
sot /Downloads
mozkit
organize --confirm
ls /Downloads
undo
clear
history
exit
```

New files from `touch` are empty. The downloaded placeholder contains text.
This demo assumes a fresh virtual workspace. Undo reverses only the last
sort. The Demo folder and download remain. For a repeat run, choose fresh names.

## Development Status

The project is currently under active development.

### Implemented

- [MozKit](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit)-inspired action overview. Run `sot /Downloads`, then `mozkit` to inspect each planned virtual folder creation and file move. Inspired by the Mozilla Campus Club of SLIIT's preview-before-execution workflow.
- Go application foundation
- Interactive terminal prototype
- Animated MoxyAI welcome banner and responsive prompt
- Unicode terminal rendering
- Command input
- Inline terminal scrollback
- Application metadata
- SQLite connection foundation
- SQLite compatibility tests

- Persistent virtual filesystem
- File and directory commands
- Extension-based file classification
- Organization preview
- Transactional file organization
- Undo operations
- MoxyAI offline assistant
- Sorty Wave animated progress indicator
- Command history
- Simulated download command

### Future Releases

- Real filesystem organization
- Multiple approved workspaces
- Advanced organization strategies
- Advanced autocomplete
- Intelligent conflict resolution
- Cross-platform distribution

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Application development |
| Bubble Tea v2 | Interactive terminal |
| Lip Gloss v2 | Terminal styling |
| Bubbles v2 | Terminal components |
| SQLite | Persistent local storage |
| Testify | Automated testing |
| JSON | Application configuration |

## Getting Started

### Prerequisites

- Go 1.27.5 or later
- Git
- A Unicode-compatible terminal

### Clone

After the public repository becomes available:

```bash
git clone https://github.com/DevSoft-LK/sorty-cli.git
cd sorty-cli
```

### Download Dependencies

```bash
go mod download
```

### Run

```bash
go run ./cmd/sorty
```

### Build

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -buildvcs=false -o bin/sorty.exe ./cmd/sorty
```

On Windows, run `./scripts/package-windows.ps1` from the repository root
after testing. It embeds all sizes from `assets/Sorty-CLI.ico` into the
executable using Windows resource APIs, then creates the x64 ZIP and
checksum in the ignored `dist` directory. A plain Go build skips this step.

### Test

```bash
go test ./... -v
```

### Static Analysis

```bash
go vet ./...
```

## Command guide

| Command | Description |
|---|---|
| help, about, version, exit | Explore Sorty or leave the session |
| ls, cd, pwd, mkdir, touch, cat | Navigate and manage virtual entries |
| det, sot, organize, undo | Inspect, preview, confirm and reverse sorting |
| download | Simulate a download into /Downloads. Esc cancels |
| hi, moxyai, mozkit | Greet Moxy, ask for offline advice and inspect a pending plan |
| history, clear, echo, date | Recall commands, clear the display, print text and show local time |

Use Up and Down for recall and Tab for completion. Try `orgnize` and press
Tab to edit Moxy's suggestion. Only Enter runs the command. See the
[command reference](docs/commands/reference.md) for examples and aliases.

## Privacy

Sorty CLI does not require:

- User accounts
- Cloud services
- Internet connectivity during normal operation
- Paid subscriptions
- Telemetry
- External AI services

## Safety

The Mozilla Challenge Edition is designed around a virtual filesystem.
Virtual entries and the latest sort journal persist in
`%LOCALAPPDATA%\DevSoft\SortyCLI\sorty.db`. Command history is session-only.

Real filesystem organization is outside the scope of v0.1.0.

## Documentation

- [Architecture](docs/architecture/overview.md)
- [Architecture Decisions](docs/decisions/decisions.md)
- [Command Reference](docs/commands/reference.md)
- [Development Setup](docs/development/setup.md)
- [Development Roadmap](ROADMAP.md)
- [Security Policy](SECURITY.md)
- [Changelog](CHANGELOG.md)

## Contributing

Contributions are welcome.

Please review the architecture, development guidelines and project
roadmap before proposing significant changes.

## Acknowledgements

- SLIIT Mozilla Campus Club
- [MozKit by the Mozilla Campus Club of SLIIT](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit)
- Charm ecosystem
- Go community
- SQLite community

Sorty CLI is an independent DevSoft project.

## License

Released under the MIT License.

See [LICENSE](LICENSE) for details.

Copyright (c) 2026 DevSoft.
