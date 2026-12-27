# Sorty CLI

**Everything in its place.**

A modern, offline-first, interactive terminal and file organizer
developed by DevSoft.

![Version](https://img.shields.io/badge/version-0.1.0-7047C8)
![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8)
![License](https://img.shields.io/badge/license-MIT-green)
![Platform](https://img.shields.io/badge/platform-Windows-blue)
![Status](https://img.shields.io/badge/status-in_development-orange)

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

![Sorty CLI Terminal Preview](docs/screenshots/sorty-terminal-preview.png)

*Sorty CLI — Mozilla Challenge Edition. Initial interactive terminal prototype featuring the DevSoft Purple color palette.*

## Mozilla Challenge Edition

Sorty CLI v0.1.0 is being developed for the SLIIT Mozilla Campus Club
Custom Terminal Monthly Themed Challenge — December 2026.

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

### Planned for v0.1.0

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

```bash
go build -o bin/sorty.exe ./cmd/sorty
```

### Test

```bash
go test ./... -v
```

### Static Analysis

```bash
go vet ./...
```

## Available Prototype Commands

| Command | Description |
|---|---|
| help | Display available commands |
| version | Display application version |
| about | Display application information |
| exit | Close Sorty CLI |

Additional commands will become available during development.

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
