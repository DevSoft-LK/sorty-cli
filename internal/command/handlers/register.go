package handlers

import (
	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

// RegisterBuiltins registers the built-in Sorty commands.
func RegisterBuiltins(r *registry.Registry) error {
	entries := []registry.Entry{
		{
			Definition: command.Definition{Name: "moxyai", Description: "Ask Moxy AI for offline command suggestions", Usage: "moxyai [message]", Category: command.CategoryAssistant, MaxArgs: command.UnlimitedArguments},
			Handler:    MoxyAI(r),
		},
		{
			Definition: command.Definition{Name: "history", Aliases: []string{"hist"}, Usage: "history", Description: "List recent session commands (Up/Down to recall)", Category: command.CategoryUtility},
			Handler:    History,
		},
		{
			Definition: command.Definition{Name: "hi", Description: "Greet Moxy AI", Usage: "hi", Category: command.CategoryUtility, MaxArgs: 0},
			Handler:    Hi,
		},
		{
			Definition: command.Definition{
				Name:        "help",
				Description: "Display available commands or command details",
				Usage:       "help [command]",
				Category:    command.CategoryUtility,
				Aliases:     []string{"?"},
				MinArgs:     0,
				MaxArgs:     1,
			},
			Handler: Help(r),
		},
		{
			Definition: command.Definition{
				Name:        "version",
				Description: "Display Sorty version information",
				Usage:       "version",
				Category:    command.CategoryUtility,
				MinArgs:     0,
				MaxArgs:     0,
			},
			Handler: Version,
		},
		{
			Definition: command.Definition{
				Name:        "about",
				Description: "Display information about Sorty",
				Usage:       "about",
				Category:    command.CategoryUtility,
				MinArgs:     0,
				MaxArgs:     0,
			},
			Handler: About,
		},
		{
			Definition: command.Definition{
				Name:        "echo",
				Description: "Display supplied text",
				Usage:       "echo [text...]",
				Category:    command.CategoryUtility,
				MinArgs:     0,
				MaxArgs:     command.UnlimitedArguments,
			},
			Handler: Echo,
		},
		{
			Definition: command.Definition{
				Name:        "date",
				Description: "Display the current local date and time",
				Usage:       "date",
				Category:    command.CategoryUtility,
				MinArgs:     0,
				MaxArgs:     0,
			},
			Handler: Date,
		},
		{
			Definition: command.Definition{
				Name:        "clear",
				Description: "Clear the terminal display",
				Usage:       "clear",
				Category:    command.CategoryUtility,
				Aliases:     []string{"cls"},
				MinArgs:     0,
				MaxArgs:     0,
			},
			Handler: Clear,
		},
		{
			Definition: command.Definition{
				Name:        "exit",
				Description: "Exit Sorty CLI",
				Usage:       "exit",
				Category:    command.CategoryUtility,
				Aliases:     []string{"quit"},
				MinArgs:     0,
				MaxArgs:     0,
			},
			Handler: Exit,
		},
	}

	for _, entry := range entries {
		if err := r.Register(
			entry.Definition,
			entry.Handler,
		); err != nil {
			return err
		}
	}

	return nil
}
