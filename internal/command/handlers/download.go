package handlers

import (
	"context"
	"errors"
	"path"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

func (s *session) download(ctx context.Context, name string) (command.Result, error) {
	if err := filesystem.ValidateName(name); err != nil {
		return command.Result{}, err
	}
	target := path.Join("/Downloads", name)
	duplicate := func() command.Result {
		r := command.Failure("Name already in use: " + target)
		r.Code = command.ErrExecutionFailed
		r.Hint = "Try a different name. I kept the existing entry."
		return r
	}
	_, err := s.store.Stat(ctx, target)
	if err == nil {
		return duplicate(), nil
	}
	var problem *filesystem.FileSystemError
	if !errors.As(err, &problem) || problem.Code != filesystem.ErrNotFound {
		return command.Result{}, err
	}
	r := command.Info("Simulating download to " + target)
	r.Hint = "I'm preparing a virtual file. Press Esc to cancel."
	r.Download = &command.Download{Finish: func(ctx context.Context) command.Result {
		_, err := s.store.CreateFile(ctx, target, []byte("Sorty simulated download: "+name+"\n"))
		if err != nil {
			var problem *filesystem.FileSystemError
			if errors.As(err, &problem) && problem.Code == filesystem.ErrAlreadyExists {
				return duplicate()
			}
			failed := command.Failure("Could not save " + target)
			failed.Code = command.ErrExecutionFailed
			failed.Hint = "Check the virtual Downloads folder and try again."
			return failed
		}
		done := command.Success("100%  Saved " + target)
		done.Hint = "Download complete! Try det /Downloads."
		return done
	}}
	return r, nil
}
