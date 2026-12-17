package filesystem

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxNameRunes is the limit in Unicode code points, including the extension.
const MaxNameRunes = 255

// ValidateName checks one virtual file or directory name without changing it.
// ResolvePath handles navigation. Storage checks for sibling collisions.
func ValidateName(name string) error {
	invalid := func(reason string) error {
		return NewError(ErrInvalidName, "validate-name", name, reason)
	}
	switch {
	case !utf8.ValidString(name):
		return invalid("name must be valid UTF-8")
	case name == "":
		return invalid("name cannot be empty")
	case utf8.RuneCountInString(name) > MaxNameRunes:
		return invalid("name exceeds 255 Unicode code points")
	case name == "." || name == "..":
		return invalid("dot and double dot are reserved for navigation")
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return invalid("name cannot contain control characters")
	case strings.TrimSpace(name) != name:
		return invalid("name cannot start or end with whitespace")
	case strings.HasSuffix(name, "."):
		return invalid("name cannot end with a period")
	case strings.ContainsAny(name, `/\`):
		return invalid("expected one name without path separators")
	case strings.ContainsAny(name, `<>:"|?*`):
		return invalid(`name cannot contain < > : " | ? or *`)
	case reservedDeviceName(name):
		return invalid("name is reserved for a Windows device")
	}
	return nil
}

// Device names remain reserved with extensions, including multiple suffixes.
func reservedDeviceName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if !strings.HasPrefix(base, "COM") && !strings.HasPrefix(base, "LPT") {
		return false
	}
	digit, size := utf8.DecodeRuneInString(base[3:])
	return len(base) == 3+size && strings.ContainsRune("123456789¹²³", digit)
}
