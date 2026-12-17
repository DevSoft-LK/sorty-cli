package filesystem

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ResolvePath resolves one already-parsed argument in Sorty's virtual namespace.
// cwd must be a canonical absolute virtual path, even for absolute input.
// Resolution is lexical: storage lookups and filename policy are separate.
// Never pass the returned virtual path directly to host filesystem operations.
func ResolvePath(cwd, input string) (string, error) {
	if !path.IsAbs(cwd) || !validPathText(cwd) || path.Clean(cwd) != cwd {
		return "", NewError(ErrInvalidPath, "resolve", cwd, "expected a canonical absolute working directory")
	}
	if input == "" || !validPathText(input) {
		return "", NewError(ErrInvalidPath, "resolve", input, "expected a virtual path using / separators")
	}

	var parts []string
	if !path.IsAbs(input) && cwd != "/" {
		parts = strings.Split(cwd[1:], "/")
	}
	// Detect traversal before cleaning: path.Clean silently discards excess parents.
	for part := range strings.SplitSeq(input, "/") {
		switch part {
		case "", ".":
			continue
		case "..":
			if len(parts) == 0 {
				return "", NewError(ErrInvalidPath, "resolve", input, "cannot move above the virtual root")
			}
			parts = parts[:len(parts)-1]
		default:
			parts = append(parts, part)
		}
	}
	return "/" + strings.Join(parts, "/"), nil
}

// Exclude drive prefixes, Windows separators and terminal control characters.
func validPathText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsAny(s, ":\\") && strings.IndexFunc(s, unicode.IsControl) < 0
}
