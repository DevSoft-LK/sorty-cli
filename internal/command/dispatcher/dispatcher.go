package dispatcher

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/parser"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/command/validation"
)

// Dispatcher coordinates command parsing, validation,
// lookup and execution.
type Dispatcher struct {
	registry *registry.Registry
}

// New creates a dispatcher using the supplied registry.
func New(commandRegistry *registry.Registry) *Dispatcher {
	return &Dispatcher{
		registry: commandRegistry,
	}
}

// Execute processes raw terminal input.
func (d *Dispatcher) Execute(
	ctx context.Context,
	input string,
) command.Result {
	invocation, err := parser.Parse(input)

	if err != nil {
		return errorResult(err)
	}

	return d.ExecuteInvocation(ctx, invocation)
}

// ExecuteInvocation executes an already parsed command.
func (d *Dispatcher) ExecuteInvocation(
	ctx context.Context,
	invocation command.Invocation,
) command.Result {
	if err := ctx.Err(); err != nil {
		return command.Cancelled("Command cancelled.")
	}

	if d.registry == nil {
		return command.Failure(
			"Command registry is unavailable.",
		)
	}

	entry, exists := d.registry.Lookup(invocation.Name)

	if !exists {
		result := errorResult(
			command.NewError(
				command.ErrUnknownCommand,
				invocation.Name,
				"Unknown command.",
			),
		)
		matches := d.registry.Suggest(invocation.Name)
		switch len(matches) {
		case 0:
			result.Message += " Type help for available commands."
		case 1:
			result.Hint = "Did you mean: " + matches[0] + "?"
			if invocation.Raw != "" {
				line := []rune(invocation.Raw)
				first := 0
				for first < len(line) && unicode.IsSpace(line[first]) {
					first++
				}
				start, end, _ := parser.CompletionToken(line, first)
				result.Correction = string(line[:start]) + matches[0] + string(line[end:])
			}
		default:
			result.Hint = "Did you mean one of these? " + strings.Join(matches, ", ")
		}
		return result
	}

	if err := validation.ValidateArguments(
		entry.Definition,
		invocation.Args,
	); err != nil {
		result := errorResult(err)
		result.Hint = "Try help " + entry.Definition.Name + " for usage."
		return result
	}

	if err := ctx.Err(); err != nil {
		return command.Cancelled("Command cancelled.")
	}

	result, err := entry.Handler(
		ctx,
		invocation.Args,
	)

	if err != nil {
		result := errorResult(err)
		if result.Code == command.ErrUnknownCommand && entry.Definition.Name == "help" && len(invocation.Args) == 1 {
			if names := d.registry.Suggest(invocation.Args[0]); len(names) == 1 {
				result.Hint = "Did you mean: help " + names[0] + "?"
				result.Correction = "help " + names[0]
			}
		}
		return result
	}

	return result
}

// errorResult converts execution errors into safe,
// user-facing command results.
func errorResult(err error) command.Result {
	if errors.Is(err, context.Canceled) {
		return command.Cancelled("Command cancelled.")
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return command.Cancelled("Command timed out.")
	}

	var commandError *command.CommandError

	if errors.As(err, &commandError) {
		if commandError.Code == command.ErrCancelled {
			return command.Cancelled(commandError.Error())
		}

		result := command.Failure(commandError.Error())
		result.Code = commandError.Code
		return result
	}

	return command.Failure(
		"An unexpected error occurred while executing the command.",
	)
}
