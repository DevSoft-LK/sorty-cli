package handlers

import (
	"fmt"
	"path"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

// mozkitOverview inspects the saved preview without running or replacing it.
func mozkitOverview(plan *filesystem.MoveBatch) command.Result {
	r := command.Info("MozKit  /  Action overview")
	r.Action = command.ActionMozKit
	r.Lines = []string{"Inspired by MozKit from the Mozilla Campus Club of SLIIT.", ""}
	if plan == nil {
		r.Lines = append(r.Lines,
			"No pending sort. Try this walkthrough:",
			"  01  det /Downloads   Inspect file categories",
			"  02  sot /Downloads   Preview sorting",
			"  03  mozkit           Inspect planned actions",
		)
		r.Hint = "You can inspect a plan before deciding whether to apply it."
		return r
	}
	r.Lines = append(r.Lines, "Pending preview  "+plan.Dir)
	step := 0
	add := func(action, detail string) {
		step++
		r.Lines = append(r.Lines, fmt.Sprintf("  %02d  %-6s  %s", step, action, detail))
	}
	for _, group := range plan.Groups {
		if group.New {
			add("CREATE", group.Folder+"/")
		}
		for _, name := range group.Files {
			add("MOVE", name+" -> "+path.Join(group.Folder, name))
		}
	}
	r.Lines = append(r.Lines, "", fmt.Sprintf("%d planned actions. No changes made.", step), confirmation)
	r.Hint = "Paths are relative to the preview folder. I'll recheck for conflicts when you confirm."
	return r
}
