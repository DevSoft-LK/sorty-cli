package filesystem

import (
	"errors"
	"io/fs"
	"path"
	"testing"
)

func TestResolvePath(t *testing.T) {
	for _, tc := range []struct{ name, cwd, input, want string }{
		{"root", "/", "/", "/"},
		{"reset", "/A/B", "/", "/"},
		{"absolute", "/A/B", "/Pictures/Photo.JPG", "/Pictures/Photo.JPG"},
		{"relative", "/Downloads", "report.pdf", "/Downloads/report.pdf"},
		{"current", "/Music", ".", "/Music"},
		{"parent", "/Documents/Uni", "..", "/Documents"},
		{"exact root", "/A/B", "../..", "/"},
		{"sibling", "/Downloads", "../Documents/Report 01.pdf", "/Documents/Report 01.pdf"},
		{"multiple separators", "/A", "B///C/./D/../", "/A/B/C"},
		{"leading separators", "/A", "///B//C", "/B/C"},
		{"unicode", "/", "සටහන්/🦊.txt", "/සටහන්/🦊.txt"},
		{"literal dots", "/", ".../.hidden", "/.../.hidden"},
		{"spaces", "/", "University  Documents/Week 1", "/University  Documents/Week 1"},
		{"no expansion", "/Home", "~/$HOME", "/Home/~/$HOME"},
		{"absolute parent", "/A", "/B/../C", "/C"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolvePath(tc.cwd, tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestResolvePathRejectsInvalidPaths(t *testing.T) {
	for _, tc := range []struct {
		name, cwd, input string
		badCWD           bool
	}{
		{"above root", "/", "..", false},
		{"excess parents", "/A", "../../B", false},
		{"absolute escape", "/A/B", "/../B", false},
		{"escape after cancellation", "/", "A/../../A", false},
		{"missing argument", "/", "", false},
		{"drive", "/", "C:/Users", false},
		{"backslash", "/", "a\\b", false},
		{"nul", "/", "a\x00b", false},
		{"invalid utf8", "/", "\xff", false},
		{"escape sequence", "/", "\x1b[2J", false},
		{"newline", "/", "a\nb", false},
		{"relative cwd", "A", "file", true},
		{"empty cwd", "", "/file", true},
		{"unclean cwd", "/A/../B", "file", true},
		{"control in cwd", "/A\t", "file", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolvePath(tc.cwd, tc.input)
			bad := tc.input
			if tc.badCWD {
				bad = tc.cwd
			}
			var detail *FileSystemError
			if got != "" || !errors.Is(err, fs.ErrInvalid) || !errors.As(err, &detail) || detail.Code != ErrInvalidPath || detail.Op != "resolve" || detail.Path != bad {
				t.Fatalf("unexpected resolution %q, %#v", got, err)
			}
		})
	}
}

func FuzzResolvePath(f *testing.F) {
	f.Add("/Downloads", "../My Folder/a.pdf")
	f.Add("/", "../x")
	f.Add("/a", "./b//c")
	f.Fuzz(func(t *testing.T, cwd, input string) {
		got, err := ResolvePath(cwd, input)
		if err != nil {
			if got != "" || !errors.Is(err, fs.ErrInvalid) {
				t.Fatalf("unexpected failure %q, %v", got, err)
			}
			return
		}
		if !path.IsAbs(got) || path.Clean(got) != got {
			t.Fatalf("noncanonical path %q", got)
		}
		again, err := ResolvePath(got, ".")
		if err != nil || again != got {
			t.Fatalf("unstable resolution %q -> %q, %v", got, again, err)
		}
	})
}
