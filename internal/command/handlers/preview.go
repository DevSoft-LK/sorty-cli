package handlers

import (
	"context"
	"fmt"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
	"github.com/DevSoft-LK/sorty-cli/internal/organization"
)

func (s *session) previewResult(dir string, nodes []filesystem.Node, plan []organization.Destination) command.Result {
	r := command.Info("Sorting preview  " + dir)
	if len(plan) == 0 {
		r.Hint = "I found no files directly in this folder."
		r.Lines = []string{"Nothing to sort."}
		return r
	}
	ready, conflicts := 0, 0
	batch := &filesystem.MoveBatch{Dir: dir, Snapshot: nodes}
	for _, dest := range plan {
		group := filesystem.MoveGroup{Folder: dest.Name, New: dest.New}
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
				group.Files = append(group.Files, file.Name)
			}
			r.Lines = append(r.Lines, line)
		}
		batch.Groups = append(batch.Groups, group)
	}
	r.Lines = append(r.Lines, "", fmt.Sprintf("Ready %d   Conflicts %d   No changes made.", ready, conflicts))
	if conflicts > 0 {
		r.Hint = "Sorting is blocked. Resolve the conflicts and preview again."
	} else {
		s.pending = batch
		r.Hint = "Run organize --confirm to sort or organize --cancel to discard."
		r.Lines = append(r.Lines, confirmation)
	}
	return r
}

const confirmation = "Apply: organize --confirm   Cancel: organize --cancel"

func (s *session) organize(ctx context.Context, option string) (command.Result, error) {
	batch := s.pending
	if batch == nil {
		return command.Warning("No pending sort. Run sot [path] for a conflict-free preview first."), nil
	}
	switch option {
	case ".":
		r := command.Info("Pending sort  " + batch.Dir)
		r.Lines = []string{confirmation}
		return r, nil
	case "--cancel":
		s.pending = nil
		return command.Cancelled("Sorting cancelled. No changes made."), nil
	case "--confirm":
		s.pending = nil
		if err := s.store.MoveFiles(ctx, *batch); err != nil {
			return command.Result{}, err
		}
		moved := 0
		for _, group := range batch.Groups {
			moved += len(group.Files)
		}
		r := command.Success(fmt.Sprintf("Sorted %s   Files moved %d   Folders %d", batch.Dir, moved, len(batch.Groups)))
		r.Hint = fmt.Sprintf("All sorted! Try ls %q to see the folders or undo to restore them.", batch.Dir)
		return r, nil
	default:
		return command.Warning(confirmation), nil
	}
}
