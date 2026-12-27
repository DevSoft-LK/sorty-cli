package handlers

import (
	"fmt"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/organization"
)

func previewResult(dir string, plan []organization.Destination) command.Result {
	r := command.Info("Sorting preview  " + dir)
	if len(plan) == 0 {
		r.Hint = "I found no files directly in this folder."
		r.Lines = []string{"Nothing to sort."}
		return r
	}
	ready, conflicts := 0, 0
	for _, dest := range plan {
		label := dest.Name + "/"
		switch {
		case dest.New:
			label += "  (new)"
		case dest.Blocked:
			label += "  (blocked by a file)"
		default:
			label += "  (existing)"
		}
		r.Lines = append(r.Lines, "", label)
		for _, file := range dest.Files {
			line := "  " + file.Name
			if file.Conflict {
				conflicts++
				line += "  [conflict]"
			} else {
				ready++
			}
			r.Lines = append(r.Lines, line)
		}
	}
	r.Lines = append(r.Lines, "", fmt.Sprintf("Ready %d   Conflicts %d   No changes made.", ready, conflicts))
	r.Hint = fmt.Sprintf("I'd group these files into %d folders.", len(plan))
	if len(plan) == 1 {
		r.Hint = "I'd group these files into one folder."
	}
	if conflicts > 0 {
		r.Hint = "I marked conflicts. I won't overwrite existing entries."
	}
	return r
}
