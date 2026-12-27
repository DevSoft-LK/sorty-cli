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

![Sorty CLI Terminal Preview](assets/sorty-demo.gif)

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