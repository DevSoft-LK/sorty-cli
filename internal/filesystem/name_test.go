package filesystem

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

func TestValidateNameAcceptsSingleNames(t *testing.T) {
	for _, name := range []string{
		"Report.pdf", "report.pdf", "My  Documents", ".gitignore", "archive.tar.gz",
		"සටහන් 01.PDF", "写真.png", "📁 Projects", "e\u0301", "a\u00a0b",
		"COM", "LPT", "COM12", "console", "COM10.txt", "LPT0", ".CON", "auxiliary.pdf",
		strings.Repeat("🦊", 255),
	} {
		if err := ValidateName(name); err != nil {
			t.Errorf("ValidateName(%q): %v", name, err)
		}
	}
}

func TestValidateNameRejectsInvalidNames(t *testing.T) {
	names := []string{
		"", "  ", ".", "..", " leading", "trailing ", "\u00a0start", "end\u2003", "file.",
		"a\x00b", "a\nb", "a\x1bb", "a\x7fb", "a\u0085b", "\xff",
		"CON", "nUl.tar.gz", "PRN", "aux .txt", "COM1", "com9.csv", "LPT1", "lpt9",
		"COM¹.txt", "LPT²", "com³", "CONIN$", "conout$.log",
		strings.Repeat("x", 256), strings.Repeat("🦊", 256),
	}
	for _, r := range `<>:"/\|?*` {
		names = append(names, "a"+string(r)+"b")
	}
	for _, name := range names {
		err := ValidateName(name)
		var detail *FileSystemError
		if !errors.Is(err, fs.ErrInvalid) || !errors.As(err, &detail) ||
			detail.Code != ErrInvalidName || detail.Op != "validate-name" || detail.Path != name || detail.Message == "" {
			t.Errorf("ValidateName(%q) returned %#v", name, err)
		}
	}
}

func TestNodeValidateUsesNamePolicy(t *testing.T) {
	now := time.Unix(1000, 0).UTC()
	for _, kind := range []NodeKind{KindFile, KindDirectory} {
		n := Node{ID: 2, ParentID: RootID, Kind: kind, Name: "NUL.txt", CreatedAt: now, ModifiedAt: now}
		var detail *FileSystemError
		if err := n.Validate(); !errors.As(err, &detail) || detail.Code != ErrInvalidName {
			t.Errorf("%s accepted a reserved name or lost its error: %v", kind, err)
		}
	}
}

func TestFileSystemErrorFormatting(t *testing.T) {
	err := NewError(ErrInvalidName, "validate-name", "a\x1b[2J\nb", "control character")
	if got, want := err.Error(), `validate-name "a\x1b[2J\nb": control character`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if errors.Is(NewError("other", "lookup", "/x", "other failure"), fs.ErrInvalid) {
		t.Fatal("unrelated errors must not match fs.ErrInvalid")
	}
}
