package organization

import (
	"context"
	"errors"
	"path"

	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

type Destination struct {
	Name         string
	New, Blocked bool
	Files        []Proposal
}

type Proposal struct {
	Name     string
	Conflict bool
}

// Preview follows the same category order as Inspect. Storage handles
// case-insensitive matches and returns the spelling of existing folders.
func Preview(ctx context.Context, store filesystem.Store, dir string, nodes []filesystem.Node) ([]Destination, error) {
	var plan []Destination
	for _, group := range Inspect(nodes).Groups {
		target := path.Join(dir, group.Name)
		entry, err := store.Stat(ctx, target)
		dest := Destination{Name: group.Name}
		switch {
		case missing(err):
			dest.New = true
		case err != nil:
			return nil, err
		default:
			dest.Name = entry.Name
			dest.Blocked = !entry.IsDirectory()
		}
		for _, n := range nodes {
			if n.IsDirectory() || Category(n.Name) != group.Name {
				continue
			}
			file := Proposal{Name: n.Name, Conflict: dest.Blocked}
			if !dest.New && !dest.Blocked {
				_, err := store.Stat(ctx, path.Join(target, n.Name))
				if err != nil && !missing(err) {
					return nil, err
				}
				file.Conflict = err == nil
			}
			dest.Files = append(dest.Files, file)
		}
		plan = append(plan, dest)
	}
	return plan, nil
}

func missing(err error) bool {
	var problem *filesystem.FileSystemError
	return errors.As(err, &problem) && problem.Code == filesystem.ErrNotFound
}
