package validation

import (
	"fmt"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// ValidateArguments checks whether an invocation satisfies
// the registered command's argument requirements.
func ValidateArguments(
	definition command.Definition,
	args []string,
) error {
	count := len(args)

	if count < definition.MinArgs {
		return command.NewError(
			command.ErrInvalidArguments,
			definition.Name,
			fmt.Sprintf(
				"Expected at least %d argument(s), received %d. Usage: %s",
				definition.MinArgs,
				count,
				definition.Usage,
			),
		)
	}

	if definition.MaxArgs != command.UnlimitedArguments &&
		count > definition.MaxArgs {
		return command.NewError(
			command.ErrInvalidArguments,
			definition.Name,
			fmt.Sprintf(
				"Expected at most %d argument(s), received %d. Usage: %s",
				definition.MaxArgs,
				count,
				definition.Usage,
			),
		)
	}

	return nil
}
