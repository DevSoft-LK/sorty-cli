# Virtual entry names

Use `filesystem.ValidateName` for one file or directory name. It accepts valid
UTF-8 containing 1 to 255 Unicode code points, including the extension.
It preserves case, internal spaces, combining marks and original spelling.
Examples include `.gitignore`, `My  Documents` and `සටහන් 01.PDF`.

The validator rejects leading or trailing Unicode whitespace, control
characters, trailing periods, the navigation tokens `.` and `..`, and
these characters: `< > : " / \ | ? *`. Windows device names remain reserved
regardless of case or extensions. These include CON, PRN, AUX, NUL, CONIN$,
CONOUT$, and COM or LPT followed by 1–9 or ¹, ² or ³. For example, `nul.tar.gz`
is reserved and `COM10.txt` is allowed.

`Node.Validate` applies this rule to non-root entries. The root keeps its
special name `/`. Invalid names return a `*FileSystemError` with code
`ErrInvalidName` and match `fs.ErrInvalid`. Render the formatted error to
escape control characters. Its Path field retains the original input.

`ResolvePath` handles lexical navigation independently. Storage must check
case-insensitive sibling uniqueness separately. Validation never renames
an entry or accesses the host filesystem.
