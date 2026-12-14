# Security Policy

## Overview

Sorty CLI prioritizes user privacy, data integrity and safe file
organization.

## Supported Versions

The project is currently under active pre-release development.

| Version | Status |
|---|---|
| 0.1.0 development | Active development |
| Earlier versions | Not released |

No stable release is currently available.

## Reporting a Vulnerability

Security vulnerabilities should be reported privately.

Once the public repository is available, use GitHub private
vulnerability reporting if enabled.

Repository:

https://github.com/DevSoft-LK/sorty-cli

Do not publicly disclose sensitive vulnerability details before
the maintainers have had an opportunity to investigate.

Include:

- Affected version.
- Operating system.
- Vulnerability description.
- Reproduction steps.
- Expected behavior.
- Actual behavior.
- Potential impact.

Do not include passwords, private files or unnecessary personal data.

## Security Model

The initial Mozilla Challenge Edition uses a virtual filesystem.

Virtual filesystem commands must not access or modify personal
operating system files.

Application-owned storage is permitted for:

- SQLite databases.
- JSON configuration.
- Application-generated data.

## Planned Safety Guarantees

- Virtual root boundary enforcement.
- No silent file overwrites.
- Unique entry names.
- Validated virtual paths.
- Directory cycle prevention.
- Mandatory organization preview.
- Explicit organization confirmation.
- Transactional organization.
- Transactional undo.
- Operation history preservation.
- Database corruption detection.

These guarantees must be implemented and tested before the release
is considered ready.

## Privacy

Sorty CLI does not require:

- User accounts.
- Cloud storage.
- External AI APIs.
- Telemetry.
- Advertising services.

## MoxyAI

MoxyAI is a simulated offline assistant.

It must not execute commands autonomously or transmit user data
to external services.

## Dependency Security

Dependencies should remain version-pinned.

Dependency changes require review.

Security updates should be evaluated for compatibility before
adoption.

## Future Real Filesystem Support

Real filesystem organization requires additional safeguards,
including:

- Explicit workspace authorization.
- Filesystem boundary enforcement.
- Symlink and junction protection.
- Safe no-overwrite file movement.
- File identity verification.
- Crash recovery.
- Cross-process operation coordination.

Real filesystem support is outside the v0.1.0 release scope.

## Disclaimer

Sorty CLI is provided under the MIT License without warranty.

Users should review organization previews and maintain appropriate
backups when future real filesystem features become available.