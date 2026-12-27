package handlers

import (
	"context"
	"strings"
	"time"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// Hi greets the user offline.
func Hi(ctx context.Context, _ []string) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}
	return command.Result{Status: command.StatusInfo, Message: "Hi! I am Moxy AI.", Action: command.ActionGreet}, nil
}

// Echo displays the supplied arguments.
func Echo(
	ctx context.Context,
	args []string,
) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}

	return command.Info(
		strings.Join(args, " "),
	), nil
}

// Date displays the current local date and time.
func Date(
	ctx context.Context,
	_ []string,
) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}

	return command.Info(
		time.Now().Format(
			"Monday, 02 January 2006 | 15:04:05 MST",
		),
	), nil
}

// History requests the current shell's command list.
func History(ctx context.Context, _ []string) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}
	return command.Result{Status: command.StatusInfo, Action: command.ActionHistory}, nil
}

// Clear requests that the terminal display be cleared.
func Clear(
	ctx context.Context,
	_ []string,
) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}

	return command.Result{
		Status: command.StatusInfo,
		Action: command.ActionClear,
	}, nil
}

// Exit requests graceful application shutdown.
func Exit(
	ctx context.Context,
	_ []string,
) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}

	return command.Result{
		Status:  command.StatusInfo,
		Message: "Goodbye from Sorty.",
		Action:  command.ActionExit,
	}, nil
}
