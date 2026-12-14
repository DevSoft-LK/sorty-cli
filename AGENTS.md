# Sorty CLI — AI Agent Instructions

## Project Identity

- Product: Sorty CLI
- Developer: DevSoft
- Version: 0.1.0
- Edition: Mozilla Challenge Edition
- Module: github.com/DevSoft-LK/sorty-cli
- Language: Go
- License: MIT
- Primary platform: Windows

## Project Principles

1. Offline-first.
2. Free forever.
3. No telemetry.
4. No user accounts.
5. No cloud dependency.
6. No external AI services.
7. Safety before convenience.
8. Maintainable architecture.
9. Test-driven financial-free file operations.
10. Incremental development.

## Release Scope

Version 0.1.0 is a virtual-filesystem-only release.

Do not implement real filesystem organization unless explicitly
authorized by the project owner.

Application-owned databases, configuration files and build artifacts
are permitted.

## Architecture

Follow modular Clean Architecture.

Maintain separation between:

- Presentation
- Command processing
- Application use cases
- Domain models
- Core organization logic
- Filesystem adapters
- Storage infrastructure

Domain and core packages must not depend on terminal frameworks
or concrete storage implementations.

Use focused interfaces and constructor-based dependency injection
where appropriate.

Avoid unnecessary abstractions.

## Technology Stack

Use the approved dependencies:

| Dependency | Version |
|---|---|
| Go | 1.27.5 |
| charm.land/bubbletea/v2 | v2.3.0 |
| charm.land/lipgloss/v2 | v2.1.1 |
| charm.land/bubbles/v2 | v2.2.2 |
| modernc.org/sqlite | v1.64.0 |
| github.com/stretchr/testify | v1.12.1 |

Cobra is optional and deferred until direct command mode is implemented.

Do not upgrade dependencies without approval.

## Development Rules

- Use idiomatic Go.
- Keep functions focused.
- Use descriptive names.
- Handle errors explicitly.
- Wrap errors with useful context.
- Use context.Context for cancellable operations.
- Avoid global mutable application state.
- Avoid unnecessary goroutines.
- Avoid panic for recoverable errors.
- Keep main.go lightweight.
- Do not create empty future packages.
- Do not add speculative features.
- Do not silently change approved architecture decisions.

## Virtual Filesystem Safety

- Never interpret virtual paths as operating system paths.
- Prevent navigation above the virtual root.
- Prevent duplicate names within a directory.
- Never overwrite existing virtual entries silently.
- Prevent directory cycles.
- Validate names and paths.
- Require preview before organization.
- Require explicit organization confirmation.
- Revalidate plans inside transactions.
- Preserve operation history.
- Prevent repeated undo.
- Roll back failed operations.
- Never silently reset a corrupted database.

## Database Rules

- Use SQLite through database/sql.
- Use the approved pure-Go SQLite driver.
- Enable foreign key enforcement for every connection.
- Use parameterized SQL.
- Use versioned migrations.
- Use transactions for multi-step mutations.
- Do not silently ignore database errors.
- Do not modify production data during tests.
- Use temporary databases or in-memory databases for tests.

## Terminal Rules

- Use Bubble Tea v2.
- Use Lip Gloss v2.
- Use Bubbles v2.
- Preserve inline terminal scrollback.
- Avoid full-screen mode unless approved.
- Keep command output readable.
- Use semantic colors.
- Provide appropriate Unicode fallbacks.
- Do not execute operating system shell commands.

## MoxyAI Rules

MoxyAI is a simulated offline assistant.

- Use deterministic rules and predefined responses.
- Randomized predefined greetings are permitted.
- Clearly identify its simulated nature.
- Do not use external AI APIs.
- Do not download language models.
- Do not execute commands autonomously.
- Do not modify files without user authorization.

## Sorty Wave Rules

- Use a continuous animated wave.
- Report actual operation progress.
- Do not report 100% before successful commit.
- Distinguish success, failure and cancellation.
- Artificial progress is permitted only for the simulated download
  command.

## Testing

Use Go testing and Testify.

Place unit tests alongside implementation files.

Use dedicated integration and safety test directories when needed.

### Required Verification

```bash
go fmt ./...
go test ./... -v
go vet ./...
```

### Coverage

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### Coverage Targets

- Overall coverage: at least 85%.
- Core and virtual filesystem coverage: at least 95%.
- Mandatory safety scenarios: all must pass.
- Critical defects: zero.

## Git Workflow

The project owner manages Git through VS Code Source Control.

AI agents must not independently:

- Create commits.
- Push changes.
- Create remote repositories.
- Rewrite Git history.
- Delete branches.
- Publish releases.

Explicit authorization is required.

## Documentation

Update relevant documentation when behavior changes.

Important documents:

- README.md
- ROADMAP.md
- CHANGELOG.md
- SECURITY.md
- docs/architecture/overview.md
- docs/decisions/decisions.md
- docs/commands/reference.md
- docs/development/setup.md

## Completion Criteria

A task is complete only when:

- Implementation matches approved requirements.
- Code compiles.
- Relevant tests pass.
- Static analysis passes.
- Safety requirements are preserved.
- Documentation reflects actual behavior.
- Known limitations are disclosed.