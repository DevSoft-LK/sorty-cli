package handlers

import (
	"context"
	"fmt"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

// Version displays application version information.
func Version(
	ctx context.Context,
	_ []string,
) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}

	return command.Info(
		fmt.Sprintf(
			"%s v%s",
			config.AppName,
			config.AppVersion,
		),
	), nil
}

// About displays application information.
func About(
	ctx context.Context,
	_ []string,
) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}

	return command.Result{
		Status:  command.StatusInfo,
		Message: config.AppName,
		Lines: []string{
			config.AppTagline,
			"",
			"An interactive terminal and intelligent file organizer.",
			"",
			"Version      " + config.AppVersion,
			"Edition      " + config.AppEdition,
			"Developer    " + config.AppAuthor,
			"Filesystem   " + config.AppMode,
			"License      MIT",
			"",
			"● Virtual mode — prototype",
			"",
			"Built with Go, Bubble Tea and SQLite.",
			"",
			"Type help to explore available commands.",
		},
	}, nil
}
