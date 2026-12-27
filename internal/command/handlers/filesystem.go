package handlers

import (
	"context"
	"errors"
	"fmt"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

func RegisterFilesystem(r *registry.Registry, store filesystem.Store) error {
	return r.Register(command.Definition{Name: "ls", Usage: "ls [path]", Description: "List virtual files and folders", Category: command.CategoryFilesystem, MaxArgs: 1}, List(store))
}

func List(store filesystem.Store) command.Handler {
	return func(ctx context.Context, args []string) (command.Result, error) {
		input := "/"
		if len(args) > 0 {
			input = args[0]
		}
		nodes, err := store.List(ctx, input)
		if err != nil {
			var problem *filesystem.FileSystemError
			if errors.As(err, &problem) {
				return command.Result{}, command.WrapError(command.ErrExecutionFailed, "ls", problem.Error(), err)
			}
			return command.Result{}, command.WrapError(command.ErrExecutionFailed, "ls", "Cannot list virtual folder.", err)
		}
		lines := make([]string, 0, len(nodes))
		for _, n := range nodes {
			if n.IsDirectory() {
				lines = append(lines, n.Name+"/")
			} else {
				lines = append(lines, fmt.Sprintf("%s  (%d B)", n.Name, n.Size))
			}
		}
		if len(lines) == 0 {
			return command.Info("Empty folder."), nil
		}
		return command.Result{Status: command.StatusInfo, Lines: lines}, nil
	}
}
