package shell

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

// Run initializes and starts the interactive Sorty terminal.
func Run() error {
	commandRegistry := registry.New()

	if err := handlers.RegisterBuiltins(commandRegistry); err != nil {
		return fmt.Errorf(
			"unable to register built-in commands: %w",
			err,
		)
	}

	commandDispatcher := dispatcher.New(commandRegistry)

	model := NewModel(commandDispatcher)

	program := tea.NewProgram(newWelcomeModel(model))

	_, err := program.Run()

	return err
}
