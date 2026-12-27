# Sorty CLI — Architecture Overview

## 1. Architecture Style

Sorty CLI follows modular Clean Architecture with incremental
implementation.

The architecture separates terminal presentation, command processing,
application workflows, domain logic and infrastructure.

## 2. High-Level Architecture

```mermaid
flowchart TD
    User[User] --> Terminal[Interactive Terminal]
    Terminal --> Commands[Command Processing]
    Commands --> Application[Application Use Cases]
    Application --> Core[Organization Core]
    Application --> Domain[Domain Models]
    Core --> Domain
    Application --> Contracts[Filesystem and Storage Contracts]
    Virtual[Virtual Filesystem Adapter] --> Contracts
    Virtual --> SQLite[(SQLite)]
    Application --> Config[Configuration]
    Config --> JSON[(JSON)]
```

## 3. Architecture Layers

### Presentation

Responsibilities:

- Interactive terminal.
- Command input.
- Styled output.
- Themes.
- Progress indicators.
- Confirmation interfaces.

Technologies:

- Bubble Tea v2.
- Lip Gloss v2.
- Bubbles v2.

### Command Processing

Responsibilities:

- Command parsing.
- Command registry.
- Argument validation.
- Command dispatch.
- Structured command results.

Commands must not contain unnecessary storage or rendering logic.

### Application

Responsibilities:

- Application initialization.
- Session management.
- Use case orchestration.
- Organization workflows.
- Transaction coordination.

### Domain

Responsibilities:

- Filesystem entities.
- Categories.
- Organization plans.
- Operation models.
- Safety rules.
- Domain validation.

Domain packages must remain independent of terminal and database
frameworks.

### Core

Responsibilities:

- Directory scanning.
- File classification.
- Organization planning.
- Conflict detection.
- Organization execution.
- Undo planning.

### Infrastructure

Responsibilities:

- Virtual filesystem implementation.
- SQLite storage.
- Database migrations.
- JSON configuration.
- Persistent application data.

## 4. Planned Project Structure

Directories are created incrementally when needed.

```text
sorty-cli/
├── cmd/
│   └── sorty/
│       └── main.go
├── internal/
│   ├── app/
│   │   ├── bootstrap/
│   │   ├── session/
│   │   └── usecases/
│   ├── domain/
│   │   ├── category/
│   │   ├── filesystem/
│   │   ├── organization/
│   │   ├── operation/
│   │   └── safety/
│   ├── core/
│   │   ├── scanner/
│   │   ├── classifier/
│   │   ├── planner/
│   │   ├── organizer/
│   │   ├── conflict/
│   │   └── undo/
│   ├── filesystem/
│   │   └── virtual/
│   ├── storage/
│   │   ├── sqlite/
│   │   │   └── migrations/
│   │   └── json/
│   ├── command/
│   │   ├── parser/
│   │   ├── registry/
│   │   ├── dispatcher/
│   │   └── handlers/
│   ├── terminal/
│   │   ├── shell/
│   │   ├── input/
│   │   ├── output/
│   │   ├── theme/
│   │   └── components/
│   │       └── wave/
│   ├── features/
│   │   ├── moxyai/
│   │   ├── mozkit/
│   │   ├── download/
│   │   └── history/
│   └── config/
├── tests/
│   ├── integration/
│   └── safety/
├── testdata/
│   └── fixtures/
├── docs/
│   ├── architecture/
│   ├── decisions/
│   ├── commands/
│   └── development/
├── AGENTS.md
├── README.md
├── ROADMAP.md
├── CHANGELOG.md
├── SECURITY.md
├── LICENSE
├── go.mod
└── go.sum
```

## 5. Command Execution Flow

```mermaid
flowchart LR
    Input --> Parser
    Parser --> Registry
    Registry --> Validation
    Validation --> Handler
    Handler --> UseCase[Application Use Case]
    UseCase --> Result
    Result --> Renderer
```

## 6. Virtual Filesystem

The virtual filesystem is independent of the operating system
filesystem.

The virtual root is represented by `/`.

Initial sample structure:

```text
/
├── downloads/
│   ├── assignment.pdf
│   ├── wallpaper.png
│   ├── music.mp3
│   ├── recording.mp4
│   ├── project.zip
│   ├── setup.exe
│   └── notes.txt
├── documents/
├── pictures/
└── workspace/
```

Virtual entries are persisted in SQLite.

Virtual paths must never be interpreted as operating system paths.

## 7. Storage Architecture

### SQLite

Planned tables:

| Table | Purpose |
|---|---|
| schema_migrations | Database schema versions |
| virtual_entries | Virtual files and directories |
| operations | Organization and undo operations |
| operation_items | Individual operation changes |
| command_history | Persistent command history |

Persistent command history is an optional v0.1.0 enhancement.

### JSON Configuration

JSON is used for application preferences.

Planned settings:

- Configuration schema version.
- Terminal appearance.
- Organization strategy.
- Conflict policy.
- MoxyAI preferences.
- Custom categories.

### Application Data

Planned Windows data directory:

```text
%LOCALAPPDATA%\DevSoft\SortyCLI\
├── config.json
└── sorty.db
```

## 8. Organization Workflow

```mermaid
flowchart TD
    Scan --> Classify
    Classify --> Plan
    Plan --> Preview
    Preview --> Confirm{User confirms?}
    Confirm -->|No| Cancel
    Confirm -->|Yes| Transaction
    Transaction --> Revalidate
    Revalidate --> Move
    Move --> Record[Record operation]
    Record --> Commit
    Commit --> Complete
```

Failures before commit must roll back the entire operation.

The initial release supports category-based organization.

## 9. Undo Workflow

- Locate the latest eligible organization operation.
- Validate all affected virtual entries.
- Validate original destinations.
- Reject conflicting or invalid undo requests.
- Begin a transaction.
- Restore original locations.
- Record the undo operation.
- Commit the transaction.

Undo is all-or-nothing in v0.1.0.

## 10. Terminal Design

The terminal uses inline rendering rather than a full-screen
alternate screen.

The live prompt includes a small MoxyAI face when space allows.
The face reacts to command results. The base prompt shown in history is

```text
Ask Moxy AI >
```

The `about` command reports the virtual filesystem mode.

Terminal states:

- Initializing.
- Ready.
- Executing.
- Confirming.
- Exiting.

## 11. Theme Architecture

### DevSoft Purple

| Token | Color |
|---|---|
| Primary | #7047C8 |
| Secondary | #A78BFA |
| Text | #F1F5F9 |
| Success | #22C55E |
| Warning | #F59E0B |
| Error | #EF4444 |
| Muted | #94A3B8 |

### Cyber Terminal

| Token | Color |
|---|---|
| Primary | #39FF14 |
| Secondary | #22D3EE |
| Text | #F8FAFC |
| Success | #10B981 |
| Warning | #FACC15 |
| Error | #EF4444 |
| Muted | #64748B |

### Modern Indigo

| Token | Color |
|---|---|
| Primary | #818CF8 |
| Secondary | #38BDF8 |
| Text | #E2E8F0 |
| Success | #34D399 |
| Warning | #FBBF24 |
| Error | #FB7185 |
| Muted | #94A3B8 |

Additional theme selection is optional for v0.1.0.

## 12. MoxyAI

MoxyAI is a rule-based offline assistant.

Planned responsibilities:

- Predefined greetings.
- Command explanations.
- Help responses.
- Contextual suggestions.
- Optional typo correction.

MoxyAI must not execute commands autonomously.

## 13. Sorty Wave

Sorty Wave is a continuous animated terminal progress indicator.

Planned implementation:

- Sine-wave animation.
- Unicode Braille rendering.
- Approximately 20 frames per second.
- Responsive width.
- Theme-aware colors.
- Actual operation progress.
- Success, failure and cancellation states.

Simulated progress is restricted to the fake download command.

## 14. Testing Architecture

- Unit tests alongside source files.
- Integration tests for application workflows.
- Safety tests for mandatory invariants.
- Temporary databases for storage tests.
- Manual terminal compatibility testing.

## 15. Current Implementation Status

Implemented:

- Application entry point.
- Bootstrap package.
- Application metadata.
- Terminal rendering prototype.
- SQLite connection foundation.
- SQLite compatibility tests.

All other architecture components are planned unless explicitly
marked implemented in the roadmap.