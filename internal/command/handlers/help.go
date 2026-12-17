package handlers

import (
	"context"
	"fmt"
	"strings"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

// Help creates a handler that displays registered commands.
func Help(r *registry.Registry) command.Handler {
	return func(
		ctx context.Context,
		args []string,
	) (command.Result, error) {
		if err := ctx.Err(); err != nil {
			return command.Result{}, err
		}

		if len(args) == 1 {
			return commandHelp(r, args[0])
		}

		definitions := r.List()

		lines := make([]string, 0, len(definitions)+2)

		for _, definition := range definitions {
			lines = append(
				lines,
				fmt.Sprintf(
					"%-12s %s",
					definition.Name,
					definition.Description,
				),
			)
		}

		lines = append(
			lines,
			"",
			"Type help <command> for more information.",
		)

		return command.Result{
			Status:  command.StatusInfo,
			Message: "Available commands",
			Lines:   lines,
		}, nil
	}
}

// commandHelp displays detailed information about a command.
func commandHelp(
	r *registry.Registry,
	name string,
) (command.Result, error) {
	entry, exists := r.Lookup(name)

	if !exists {
		return command.Result{}, command.NewError(
			command.ErrUnknownCommand,
			name,
			"Unknown command",
		)
	}

	definition := entry.Definition

	lines := []string{
		definition.Description,
		"Usage: " + definition.Usage,
		"Category: " + string(definition.Category),
	}

	if len(definition.Aliases) > 0 {
		lines = append(
			lines,
			"Aliases: "+strings.Join(definition.Aliases, ", "),
		)
	}

	return command.Result{
		Status:  command.StatusInfo,
		Message: definition.Name,
		Lines:   lines,
	}, nil
}
