package command

import (
	"context"
	"github.com/DevSoft-LK/sorty-cli/internal/organization"
)

// ResultStatus represents the outcome of a command.
type ResultStatus string

const (
	StatusSuccess   ResultStatus = "success"
	StatusInfo      ResultStatus = "info"
	StatusWarning   ResultStatus = "warning"
	StatusError     ResultStatus = "error"
	StatusCancelled ResultStatus = "cancelled"
)

// Action identifies a terminal-level action requested
// by a command.
type Action string

const (
	ActionNone    Action = ""
	ActionClear   Action = "clear"
	ActionHistory Action = "history"
	ActionExit    Action = "exit"
	ActionGreet   Action = "greet"
	ActionMozKit  Action = "mozkit"
)

// Result represents the structured outcome of a command.
type Result struct {
	Correction string // Editable suggestion. Never dispatched automatically.
	Download   *Download
	Hint       string // Live assistant guidance, excluded from command history.
	Details    *organization.Details
	Code       ErrorCode
	Status     ResultStatus
	Message    string
	Lines      []string
	Action     Action
}

// Download defers the virtual write until playback completes.
type Download struct {
	Finish func(context.Context) Result
}

// Success creates a successful command result.
func Success(message string) Result {
	return Result{
		Status:  StatusSuccess,
		Message: message,
	}
}

// Info creates an informational command result.
func Info(message string) Result {
	return Result{
		Status:  StatusInfo,
		Message: message,
	}
}

// Warning creates a warning command result.
func Warning(message string) Result {
	return Result{
		Status:  StatusWarning,
		Message: message,
	}
}

// Failure creates a failed command result.
func Failure(message string) Result {
	return Result{
		Status:  StatusError,
		Message: message,
	}
}

// Cancelled creates a cancelled command result.
func Cancelled(message string) Result {
	return Result{
		Status:  StatusCancelled,
		Message: message,
	}
}
