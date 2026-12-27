# Sorty CLI — Development Roadmap

## Project Overview

| Property | Value |
|---|---|
| Product | Sorty CLI |
| Developer | DevSoft |
| Language | Go |
| Target Version | v0.1.0 |
| Edition | Mozilla Challenge Edition |
| License | MIT |
| Architecture | Modular Clean Architecture |
| Primary Platform | Windows |
| Filesystem Mode | Virtual |
| Distribution | GitHub and itch.io |

> Everything in its place.

## Project Principles

- Free forever.
- Offline-first.
- Open source.
- Privacy-focused.
- No advertisements.
- No telemetry.
- No account requirements.
- Safe and predictable file operations.
- Modern interactive terminal experience.
- Maintainable and testable architecture.

---

## Phase 1 — Project Foundation

**Status:** Complete

- [x] Define project identity
- [x] Define project objectives
- [x] Select technology stack
- [x] Define functional requirements
- [x] Define safety requirements
- [x] Define challenge release scope
- [x] Design application architecture
- [x] Design project directory structure
- [x] Initialize Go module
- [x] Install pinned dependencies
- [x] Configure Git
- [x] Create initial project structure
- [x] Implement application entry point
- [x] Implement terminal rendering prototype
- [x] Verify SQLite compatibility
- [x] Create MIT License
- [x] Project documentation
- [x] Initial build and testing
- [x] Initial GitHub publication

---

## Phase 2 — Terminal Foundation

**Status:** In Progress

### Command Infrastructure

- [ ] Command domain models
- [ ] Command result models
- [ ] Command registry
- [ ] Command parser
- [ ] Quoted argument support
- [ ] Argument validation
- [ ] Command dispatcher
- [ ] Command error handling
- [ ] Command handler registration

### Terminal Interface

- [ ] Application startup banner
- [ ] Interactive terminal session
- [ ] Dynamic working directory prompt
- [ ] Terminal input management
- [ ] Terminal output rendering
- [ ] Semantic status colors
- [ ] Structured error messages
- [ ] Confirmation prompts
- [ ] Command cancellation
- [ ] Graceful application shutdown

### Testing

- [ ] Command registry tests
- [ ] Command parser tests
- [ ] Command dispatcher tests
- [ ] Argument validation tests
- [ ] Terminal model tests

---

## Phase 3 — Storage and Virtual Filesystem

**Status:** Planned

### Storage Infrastructure

- [ ] Application data directory
- [ ] SQLite database initialization
- [ ] Persistent foreign-key enforcement
- [ ] Database migration infrastructure
- [ ] Database schema validation
- [ ] Transaction management
- [ ] Database error handling
- [ ] JSON configuration infrastructure
- [ ] Default configuration
- [ ] Configuration validation
- [ ] Safe configuration persistence

### Virtual Filesystem

- [ ] Filesystem domain models
- [ ] Virtual filesystem interfaces
- [ ] Virtual root directory
- [ ] Virtual path resolution
- [ ] Working directory management
- [ ] Directory creation
- [ ] File creation
- [ ] File content storage
- [ ] Directory listing
- [ ] File inspection
- [ ] Virtual file movement
- [ ] Filesystem persistence
- [ ] Initial sample filesystem
- [ ] Duplicate name prevention
- [ ] Invalid name prevention
- [ ] Root boundary enforcement
- [ ] Directory cycle prevention
- [ ] Overwrite prevention

### Testing

- [ ] Database migration tests
- [ ] Storage integration tests
- [ ] Virtual filesystem unit tests
- [ ] Virtual filesystem persistence tests
- [ ] Transaction rollback tests
- [ ] Filesystem safety tests

---

## Phase 4 — Core Terminal Commands

**Status:** Planned

### Filesystem Commands

- [ ] ls — List directory contents
- [ ] cd — Change working directory
- [ ] pwd — Display working directory
- [ ] mkdir — Create virtual directories
- [ ] touch — Create virtual files
- [ ] cat — Display virtual file contents

### Utility Commands

- [ ] help — Display command documentation
- [ ] clear — Clear terminal display
- [ ] history — Display session command history
- [ ] echo — Display text
- [ ] date — Display current date and time
- [ ] version — Display application version
- [ ] about — Display application information
- [ ] exit — Close Sorty CLI

### Testing

- [ ] Filesystem command tests
- [ ] Utility command tests
- [ ] Invalid command tests
- [ ] Invalid argument tests
- [ ] Command integration tests

---

## Phase 5 — Mozilla Challenge Features

**Status:** Planned

### MoxyAI

MoxyAI is an offline, rule-based simulated assistant.

- [ ] MoxyAI response library
- [ ] Keyword matching
- [ ] Randomized predefined greetings
- [ ] Command explanations
- [ ] Styled assistant responses
- [ ] Original Unicode pixel-art mascot
- [ ] ASCII mascot fallback
- [ ] MoxyAI command integration
- [ ] MoxyAI unit tests

MoxyAI does not use external AI services, language models,
internet connections or autonomous command execution.

### MozKit Tribute

- [x] Original terminal tribute design
- [x] MozKit project acknowledgment
- [x] Styled tribute output
- [x] mozkit command integration

### Sorty Wave

A Material 3 Expressive-inspired animated terminal progress
indicator.

- [ ] Wave animation model
- [ ] Sine wave calculation
- [ ] Unicode Braille rendering
- [ ] Animation timing
- [ ] Determinate progress
- [ ] Responsive rendering
- [ ] Theme-aware colors
- [ ] Completed state
- [ ] Failed state
- [ ] Cancelled state
- [ ] Progress indicator tests

### Simulated Download

- [ ] download command
- [ ] Simulated download workflow
- [ ] Sorty Wave integration
- [ ] Virtual file creation
- [ ] Download cancellation
- [ ] Simulated download tests

The download command is a challenge simulation. It does not
perform actual network requests or download real files.

---

## Phase 6 — File Organization Engine

**Status:** Planned

### Classification

- [ ] Category domain models
- [ ] Extension normalization
- [ ] Default category definitions
- [ ] Image classification
- [ ] Video classification
- [ ] Audio classification
- [ ] Document classification
- [ ] Archive classification
- [ ] Installer classification
- [ ] Other category fallback
- [ ] Classification tests

### Directory Scanning

- [ ] Virtual directory scanner
- [ ] File metadata inspection
- [ ] Flat directory scanning
- [ ] Scan result models
- [ ] Directory scanner tests

### Organization Planning

- [ ] Organization plan models
- [ ] Organization plan items
- [ ] Destination calculation
- [ ] Conflict detection
- [ ] Default skip conflict policy
- [ ] Preview generation
- [ ] Plan validation
- [ ] Preview command
- [ ] Organization planning tests

### Organization Execution

- [ ] Mandatory preview enforcement
- [ ] Explicit user confirmation
- [ ] Plan revalidation
- [ ] Category directory creation
- [ ] Transactional virtual file movement
- [ ] Operation history persistence
- [ ] Operation result reporting
- [ ] Sorty Wave integration
- [ ] Cancellation handling
- [ ] Organize command
- [ ] Organization execution tests

### Undo Engine

- [ ] Undo domain models
- [ ] Latest operation retrieval
- [ ] Undo plan generation
- [ ] Destination conflict validation
- [ ] Transactional restoration
- [ ] Repeated undo prevention
- [ ] Undo operation history
- [ ] Undo progress reporting
- [ ] Undo command
- [ ] Undo engine tests

### Safety Verification

- [ ] Mandatory preview verification
- [ ] Confirmation enforcement verification
- [ ] Stale plan rejection
- [ ] Overwrite prevention verification
- [ ] Transaction rollback verification
- [ ] Undo conflict verification
- [ ] Concurrent operation prevention
- [ ] Operation history integrity verification

---

## Phase 7 — Optional Enhancements

**Status:** Planned

These features are secondary priorities. Implementation
depends on the remaining challenge development time.

### Themes

- [ ] Theme domain models
- [ ] Theme manager
- [ ] DevSoft Purple theme
- [ ] Cyber Terminal theme
- [ ] Modern Indigo theme
- [ ] Theme configuration persistence
- [ ] Theme preview
- [ ] theme command

### Terminal Productivity

- [ ] Persistent command history
- [ ] Up and down history navigation
- [ ] Command autocomplete
- [ ] Virtual path autocomplete
- [ ] Built-in command aliases
- [ ] Keyboard shortcuts
- [ ] tree command
- [ ] scan command
- [ ] activity command

### Configuration

- [ ] Custom file categories
- [ ] Category validation
- [ ] Category configuration persistence
- [ ] Rename conflict policy
- [ ] categories command
- [ ] config command

### MoxyAI Enhancements

- [ ] Typographical error detection
- [ ] Command suggestions
- [ ] Working directory awareness
- [ ] Context-aware recommendations
- [ ] Assistant enable and disable configuration

### Additional Features

- [ ] Virtual filesystem reset
- [ ] Reset confirmation
- [ ] Direct command execution mode
- [ ] Cobra CLI integration
- [ ] Indeterminate progress animation
- [ ] Reduced-motion support
- [ ] ASCII progress fallback

---

## Phase 8 — Release Preparation

**Status:** Planned

### Quality Assurance

- [ ] Complete automated unit testing
- [ ] Complete integration testing
- [ ] Complete mandatory safety testing
- [ ] Complete regression testing
- [ ] Verify overall statement coverage
- [ ] Verify core organization coverage
- [ ] Verify virtual filesystem coverage
- [ ] Run Go static analysis
- [ ] Verify dependency integrity
- [ ] Verify offline operation
- [ ] Verify Windows terminal compatibility
- [ ] Verify Unicode rendering
- [ ] Verify database persistence
- [ ] Verify application startup
- [ ] Verify application shutdown
- [ ] Resolve critical defects

### Documentation

- [ ] Finalize README
- [ ] Finalize command reference
- [ ] Finalize architecture documentation
- [ ] Finalize development documentation
- [ ] Update decision records
- [ ] Update changelog
- [ ] Update security policy
- [ ] Review third-party licenses
- [ ] Create application screenshots
- [ ] Create application demonstration

### Distribution

- [ ] Build Windows AMD64 executable
- [ ] Verify standalone executable
- [ ] Inspect executable size
- [ ] Generate SHA-256 checksum
- [ ] Prepare distribution archive
- [ ] Prepare release notes
- [ ] Create GitHub version tag
- [ ] Publish GitHub release
- [ ] Create itch.io project page
- [ ] Upload challenge executable
- [ ] Submit to SLIIT Mozilla challenge

---

## Challenge Development Schedule

| Date | Planned Milestone |
|---|---|
| December 14, 2026 | Project foundation |
| December 15–16, 2026 | Terminal foundation |
| December 17–18, 2026 | Storage and virtual filesystem |
| December 19, 2026 | Core filesystem commands |
| December 20, 2026 | Utility commands |
| December 21, 2026 | MoxyAI and MozKit tribute |
| December 22, 2026 | Sorty Wave and simulated download |
| December 23–24, 2026 | Classification and organization preview |
| December 25, 2026 | Organization execution |
| December 26, 2026 | Undo engine |
| December 27, 2026 | Optional enhancements |
| December 28, 2026 | Testing and quality assurance |
| December 29, 2026 | Documentation and release build |
| December 30, 2026 | GitHub release and challenge submission |
| December 31, 2026 | Contingency before challenge deadline |

**Target submission:** December 30, 2026

**Challenge deadline:** December 31, 2026, at 12:00 PM

---

## Feature Priorities

### P0 — Mandatory Challenge Features

Required for the v0.1.0 release.

- Interactive terminal
- Persistent virtual filesystem
- Core filesystem commands
- Utility commands
- Basic session history
- MoxyAI simulated assistant
- MozKit tribute
- Sorty Wave progress indicator
- Simulated download
- Extension-based file classification
- Organization preview
- Transactional organization
- Latest operation undo
- Mandatory safety verification
- Automated testing
- GitHub distribution
- itch.io challenge submission

### P1 — Optional Challenge Features

Implemented only if sufficient development time remains.

- Multiple themes
- Persistent command history
- Basic autocomplete
- Built-in aliases
- Custom categories
- Rename conflict handling
- Direct CLI execution
- Virtual filesystem reset
- Additional utility commands
- Context-aware MoxyAI suggestions
- Reduced-motion support

### P2 — Future Development

Not included in the challenge release.

- Real filesystem operations
- Approved real filesystem workspaces
- Multiple workspace management
- Advanced organization strategies
- Duplicate file detection
- SHA-256 content comparison
- Advanced conflict resolution
- Selective undo
- Persistent real filesystem recovery journal
- File identity verification
- Windows junction and symbolic link protection
- Advanced exclusion rules
- Advanced MoxyAI assistance
- Custom themes
- Custom command aliases
- Advanced history management
- Cross-platform distribution
- Performance benchmarking
- Shared Sorty Desktop organization engine
- Native installers

---

## Release Quality Gates

| Requirement | Target |
|---|---|
| Automated test pass rate | 100% |
| Overall statement coverage | At least 85% |
| Core organization coverage | At least 95% |
| Virtual filesystem coverage | At least 95% |
| Mandatory safety scenarios | 100% pass |
| Static analysis issues | 0 |
| Critical defects | 0 |
| Network dependency | None at runtime |
| Telemetry | None |
| Unauthorized real file modifications | None |

Release quality gates apply to the completed challenge
implementation, not the initial development prototype.

---

## Initial Development Baseline

Recorded on December 14, 2026.

| Metric | Result |
|---|---|
| Go version | 1.27.5 |
| Primary dependencies | 5 |
| Approved decisions | 47 |
| Defined safety requirements | 15 |
| Automated tests | 6 |
| Passed tests | 6 |
| Failed tests | 0 |
| Test pass rate | 100% |
| SQLite engine version | 3.54.1 |
| SQLite statement coverage | 64.3% |
| Overall statement coverage | Not recorded |
| Static analysis issues | 0 |
| Initial executable size | 4.52 MiB |
| Dependency integrity | Verified |
| Initial build | Passed |

The initial executable does not yet include the connected
SQLite storage infrastructure or the complete application
features.

---

## Long-Term Version Roadmap

### v0.1.0 — Mozilla Challenge Edition

- Interactive terminal
- Persistent virtual filesystem
- Core terminal commands
- Challenge-specific features
- Basic file organization
- Transactional undo

### v0.2.0 — Advanced Virtual Filesystem

- Expanded virtual filesystem capabilities
- Improved virtual file management
- Advanced virtual organization
- Improved virtual filesystem utilities

### v0.3.0 — Terminal Intelligence

- Advanced MoxyAI assistance
- Improved autocomplete
- Advanced command history
- Expanded terminal customization

### v0.4.0 — Real Filesystem Preview

- Approved real filesystem workspaces
- Read-only real filesystem scanning
- Real file classification
- Safe organization preview
- Filesystem boundary validation

### v0.5.0 — Safe Real File Organization

- Explicitly authorized real file movement
- No-overwrite operations
- Real filesystem operation history
- File identity verification
- Safe undo infrastructure

### v0.6.0 — Workspace Management

- Multiple approved workspaces
- Workspace-specific settings
- Workspace registration management
- Workspace-aware organization

### v0.7.0 — Safety and Recovery

- Persistent recovery journal
- Interrupted operation recovery
- Advanced safety policies
- Advanced conflict resolution
- Selective undo

### v0.8.0 — Cross-Platform Expansion

- Linux compatibility
- macOS compatibility
- Platform-specific safety adapters
- Cross-platform terminal verification

### v0.9.0 — Stabilization

- Performance optimization
- Comprehensive regression testing
- Security review
- Documentation improvements
- Distribution improvements

### v1.0.0 — Stable Release

- Production-ready organization engine
- Verified filesystem safety
- Reliable operation recovery
- Comprehensive automated testing
- Stable configuration formats
- Complete user documentation
- Supported distribution channels

Future version plans are provisional and may change based
on implementation results, safety requirements and user
feedback.

---

## Scope Management

The v0.1.0 Mozilla Challenge Edition is intentionally limited
to a virtual filesystem.

Real filesystem organization is deferred until the required
filesystem safety, authorization, identity verification and
recovery mechanisms have been implemented and tested.

Optional features must not delay mandatory challenge
features or compromise application safety.

---

## Roadmap Maintenance

- Update milestone checkboxes after successful verification.
- Record significant architectural changes in the decision log.
- Record release changes in CHANGELOG.md.
- Keep challenge priorities separate from future development.
- Do not mark unverified implementations as complete.
- Revise planned milestones when development constraints change.

---

## License

Sorty CLI is released under the MIT License.

Copyright (c) 2026 DevSoft.
