// Package organization classifies virtual files using local rules.
package organization

import (
	"path"
	"sort"
	"strings"

	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

func Category(name string) string {
	ext := path.Ext(name)
	if ext == name {
		return "Other"
	}
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp":
		return "Images"
	case ".pdf", ".txt", ".md", ".doc", ".docx", ".xls", ".xlsx", ".csv", ".ppt", ".pptx":
		return "Documents"
	case ".mp3", ".wav", ".flac", ".ogg", ".m4a":
		return "Audio"
	case ".mp4", ".mkv", ".avi", ".mov", ".webm":
		return "Videos"
	case ".zip", ".rar", ".7z", ".tar", ".gz":
		return "Archives"
	case ".go", ".java", ".kt", ".py", ".js", ".ts", ".html", ".css", ".rs", ".cpp", ".c":
		return "Code"
	default:
		return "Other"
	}
}

type Group struct {
	Name  string
	Count int
}

type Details struct {
	Files, Folders int
	Bytes          int64
	Groups         []Group
}

// Inspect counts direct children only. Nested files belong to their own folder.
func Inspect(nodes []filesystem.Node) *Details {
	d := new(Details)
	counts := make(map[string]int)
	for _, n := range nodes {
		if n.IsDirectory() {
			d.Folders++
			continue
		}
		d.Files++
		d.Bytes += n.Size
		counts[Category(n.Name)]++
	}
	for name, count := range counts {
		d.Groups = append(d.Groups, Group{name, count})
	}
	sort.Slice(d.Groups, func(i, j int) bool {
		a, b := d.Groups[i], d.Groups[j]
		if a.Count == b.Count {
			return a.Name < b.Name
		}
		return a.Count > b.Count
	})
	return d
}
