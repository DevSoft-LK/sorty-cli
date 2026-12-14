# Sorty CLI — Architecture Decision Register

## Purpose

Record approved product, technical and architectural decisions.

Decisions remain applicable unless superseded by a later decision.

## Approved Decisions

| ID | Decision | Resolution |
|---|---|---|
| D001 | Product name | Sorty CLI |
| D002 | Programming language | Go |
| D003 | Filesystem architecture | Hybrid virtual and real; initial scope superseded by D034 |
| D004 | Virtual filesystem persistence | Persistent with reset capability |
| D005 | Connectivity | Offline-first |
| D006 | Pricing | Free forever |
| D007 | Privacy | No telemetry |
| D008 | Workspace management | Multiple approved real workspaces; deferred |
| D009 | Terminal experience | Modern interactive terminal |
| D010 | Themes | Three built-in themes |
| D011 | Execution modes | Interactive and direct command modes |
| D012 | Command history | Advanced history management; incremental implementation |
| D013 | Autocomplete | Intelligent autocomplete; incremental implementation |
| D014 | Assistant | Integrated rule-based MoxyAI |
| D015 | Assistant capabilities | Adaptive assistance; advanced features deferred |
| D016 | Progress indicator | Custom Sorty Wave animation |
| D017 | MozKit | Styled tribute command |
| D018 | Aliases | Built-in aliases |
| D019 | Organization strategies | Six configurable strategies; category-first release |
| D020 | Directory scanning | Flat scanning |
| D021 | Conflict handling | MoxyAI-assisted resolution; initial skip policy |
| D022 | Undo | Persistent undo with future advanced capabilities |
| D023 | Safety | Configurable safety architecture; advanced features deferred |
| D024 | Terminal stack | Go, Bubble Tea, Lip Gloss, Bubbles and optional Cobra |
| D025 | Dependencies | Version-pinned dependencies |
| D026 | Filesystem safety | Layered safety architecture |
| D027 | Storage | Hybrid JSON and SQLite |
| D028 | SQLite driver | modernc.org/sqlite v1.64.0 |
| D029 | Testing | Comprehensive testing strategy |
| D030 | Test library | Testify v1.12.1 |
| D031 | Architecture | Modular Clean Architecture |
| D032 | Project structure | Comprehensive structure with incremental creation |
| D033 | Domain models | Rich models with selective value objects |
| D034 | Initial filesystem scope | Virtual-first implementation |
| D035 | Challenge scope | Mandatory features prioritized; real filesystem deferred |
| D036 | Command architecture | Function-based command registry |
| D037 | Terminal rendering | Modern inline interactive terminal |
| D038 | Database schema | Modular SQLite schema |
| D039 | Configuration | Lightweight JSON configuration |
| D040 | Virtual safety | Centralized safety rules |
| D041 | MoxyAI implementation | Context-aware rule-based assistant |
| D042 | Wave implementation | Continuous animated wave |
| D043 | Testing scope | Focused automated testing for v0.1.0 |
| D044 | MoxyAI mascot | Static colored Unicode pixel-art mascot |
| D045 | Architecture consolidation | Approved modular architecture |
| D046 | Go version | Go 1.27.5 |
| D047 | Software license | MIT |

## Decision Precedence

The latest applicable decision takes precedence when decisions
overlap.

Important scope refinements:

- D034 limits the initial implementation to the virtual filesystem.
- D035 freezes the Mozilla Challenge Edition scope.
- D043 prioritizes focused testing for the initial release.
- Advanced features remain part of the long-term roadmap.

## Release Priorities

### P0 — Mandatory

- Interactive terminal.
- Persistent virtual filesystem.
- Core terminal commands.
- Simulated download command.
- MoxyAI.
- MozKit tribute.
- Sorty Wave.
- Extension classification.
- Organization preview.
- Transactional organization.
- Undo latest operation.
- Automated testing.
- Documentation.
- GitHub and itch.io distribution.

### P1 — Optional

- Three selectable themes.
- Persistent command history.
- Basic autocomplete.
- Built-in aliases.
- Custom categories.
- Rename conflict handling.
- Direct command mode.
- Virtual filesystem reset.
- Tree command.
- Activity command.
- Scan command.
- Configuration command.
- MoxyAI typo correction.

### P2 — Deferred

- Real filesystem organization.
- Multiple approved real workspaces.
- Symlink and junction protection.
- Atomic no-overwrite real file movement.
- Real filesystem crash recovery.
- File identity verification.
- Duplicate detection.
- Selective undo.
- Additional organization strategies.
- Advanced exclusions.
- Advanced autocomplete.
- Advanced history management.
- Adaptive MoxyAI.
- Cross-platform distribution.

## Safety Decision Register

| ID | Requirement |
|---|---|
| S001 | Never modify actual user files through virtual commands |
| S002 | Enforce virtual root boundaries |
| S003 | Prevent silent overwrites |
| S004 | Enforce unique entry names |
| S005 | Validate names and paths |
| S006 | Require organization preview |
| S007 | Require explicit confirmation |
| S008 | Revalidate plans inside transactions |
| S009 | Organize transactionally |
| S010 | Undo transactionally |
| S011 | Prevent repeated undo |
| S012 | Prevent overlapping mutations |
| S013 | Never silently reset corrupted storage |
| S014 | Prevent directory cycles |
| S015 | Preserve operation history |

## Future Decisions

New decisions should use sequential identifiers beginning with D048.

Record the decision, resolution, rationale and implementation impact
when significant architectural changes are approved.