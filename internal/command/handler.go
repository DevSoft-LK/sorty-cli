package command

import "context"

// Handler executes a command with its validated arguments.
type Handler func(
	ctx context.Context,
	args []string,
) (Result, error)
