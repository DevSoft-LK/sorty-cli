# Sorty CLI — Development Setup

## 1. Requirements

- Windows 11.
- Go 1.27.5 or later.
- Git.
- Visual Studio Code.
- Unicode-compatible terminal.
- Internet access for initial dependency installation.

Normal application operation is designed to work offline.

## 2. Project Information

| Property | Value |
|---|---|
| Product | Sorty CLI |
| Module | github.com/DevSoft-LK/sorty-cli |
| Version | 0.1.0 |
| License | MIT |
| Developer | DevSoft |

## 3. Dependencies

| Dependency | Approved Version |
|---|---|
| charm.land/bubbletea/v2 | v2.3.0 |
| charm.land/lipgloss/v2 | v2.1.1 |
| charm.land/bubbles/v2 | v2.2.2 |
| modernc.org/sqlite | v1.64.0 |
| github.com/stretchr/testify | v1.12.1 |

Cobra is optional and has not been installed.

## 4. Environment Verification

```powershell
go version
git --version
go env CGO_ENABLED
```

The approved Windows development environment uses CGO disabled.

The SQLite driver does not require CGO.

## 5. Clone Repository

After repository publication:

```powershell
git clone https://github.com/DevSoft-LK/sorty-cli.git
cd sorty-cli
```

## 6. Install Dependencies

```powershell
go mod download
go mod verify
```

Do not upgrade pinned dependencies without approval.

## 7. Run Application

Execute from the project root:

```powershell
go run ./cmd/sorty
```

To return to PowerShell, enter:

```text
exit
```

## 8. Format Code

```powershell
go fmt ./...
```

## 9. Automated Tests

Run all tests:

```powershell
go test ./... -v
```

Run SQLite tests:

```powershell
go test ./internal/storage/sqlite -v
```

## 10. Test Coverage

```powershell
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Coverage targets:

- Overall: at least 85%.
- Core and virtual filesystem: at least 95%.
- Mandatory safety scenarios: all must pass.

## 11. Static Analysis

```powershell
go vet ./...
```

## 12. Build Executable

```powershell
go build -o bin/sorty.exe ./cmd/sorty
```

Run the executable:

```powershell
.\bin\sorty.exe
```

## 13. Terminal Encoding

If Unicode rendering is incorrect in PowerShell, configure UTF-8
for the current session:

```powershell
[Console]::InputEncoding = [System.Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$OutputEncoding = [Console]::OutputEncoding
```

Use a terminal font that supports Unicode and Braille characters.

## 14. Troubleshooting

### Missing go.sum Entries

Go may report missing checksums for transitive dependencies.

Follow the dependency-specific command reported by Go while preserving
approved dependency versions.

Verify afterward:

```powershell
go mod verify
```

### Undefined Package Symbol

Check:

- File exists.
- Filename ends in .go.
- File is saved.
- Package declaration is correct.
- Exported function name is correct.

Inspect recognized source files:

```powershell
go list -f '{{.GoFiles}}' ./internal/terminal/shell
```

### Unknown Command

Sorty commands and PowerShell commands are different.

For example:

```powershell
go vet ./...
```

must be executed in PowerShell, not inside Sorty Shell.

### Database Test Failure

Check:

- Dependency integrity.
- CGO configuration.
- Database initialization errors.
- Temporary directory accessibility.

## 15. Git Workflow

Use VS Code Source Control for normal project Git operations.

Review all changes before committing.

Do not commit:

- Compiled executables.
- Local SQLite databases.
- Personal configuration.
- Temporary files.
- Coverage reports.
- Build artifacts.
- Secrets.

## 16. Development Guidelines

- Read AGENTS.md.
- Follow approved architecture decisions.
- Implement features incrementally.
- Write tests for important behavior.
- Update documentation when behavior changes.
- Preserve the virtual-filesystem-only release scope.

## 17. Verification Before Commit

```powershell
go fmt ./...
go mod verify
go test ./... -v
go vet ./...
```

Review the changes in VS Code Source Control before committing.

## 18. Known Development Limitations

- Real filesystem organization is not implemented.
- Cross-platform compatibility is not verified.
- Race detector verification is deferred in the current CGO-disabled
  environment.
- The virtual filesystem is not yet connected to the terminal.
- Production database migrations are not yet implemented.