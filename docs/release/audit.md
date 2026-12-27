# Sorty CLI v0.1.0 · Windows x64 release candidate

Reviewed 27 December 2026 against the [Custom Terminal brief](https://itch.io/jam/custom-terminal-monthly-themed-challenge-sliitmozilla).
Application source at a01664d. Release preparation updated tests, documentation,
the MIT notice and packaging. No production Go changes were needed.

| Challenge area | Evidence from the extracted build |
|---|---|
| Virtual files | Created a folder and empty file, listed it, read a simulated download |
| Simulated download | Observed completion and read the offline placeholder with cat |
| Shell utilities | Ran help, clear, history, echo and date. Clear restored the banner and retained recall |
| Moxy AI | Asked how to sort files and received the preview and confirmation workflow |
| MozKit | Inspected a pending plan before confirmation. The action overview credits [MozKit](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit) |
| Sorty workflow | Sorted nine files into five folders. Restarted, undid the sort and restored nine files |

## Verification

Native Windows amd64, Go 1.27.5, CGO disabled. The extracted executable ran
with an isolated LOCALAPPDATA directory. All 22 primary commands were exercised.
The package contains the executable, quick start, command guide, MIT license
and third-party notices. The separate SHA-256 checksum matched.

- 197 top-level tests passed. Cross-package statement coverage was 90.4%
  with `go test -count=1 -v -coverpkg=./... -coverprofile=dist/all.out ./...`.
- Direct package coverage was 100% for filesystem and 98.1% for organization.
- Go vet, module verification and whitespace checks passed.

## Submission notes

Upload only the Windows ZIP as the playable build. The repository also
contains a previously tracked command.zip, which is unrelated to this build.
The executable is unsigned. Only Windows x64 was tested. Moxy uses local
rules, downloads are simulated and undo retains one sort. No public upload,
tag or jam submission was made. Review the itch page draft and add a personal
note on what you learned before submitting.
