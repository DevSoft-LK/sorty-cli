package command

import "fmt"

// ErrorCode identifies a specific command failure.
type ErrorCode string

const (
	ErrEmptyCommand      ErrorCode = "empty_command"
	ErrUnknownCommand    ErrorCode = "unknown_command"
	ErrInvalidCommand    ErrorCode = "invalid_command"
	ErrInvalidArguments  ErrorCode = "invalid_arguments"
	ErrInvalidDefinition ErrorCode = "invalid_definition"
	ErrDuplicateCommand  ErrorCode = "duplicate_command"
	ErrDuplicateAlias    ErrorCode = "duplicate_alias"
	ErrUnclosedQuote     ErrorCode = "unclosed_quote"
	ErrExecutionFailed   ErrorCode = "execution_failed"
	ErrCancelled         ErrorCode = "cancelled"
)

// CommandError represents a structured command failure.
type CommandError struct {
	Code    ErrorCode
	Command string
	Message string
	Cause   error
}

// Error implements the standard Go error interface.
func (e *CommandError) Error() string {
	if e.Command != "" {
		return fmt.Sprintf("%s: %s", e.Command, e.Message)
	}

	return e.Message
}

// Unwrap exposes the underlying error.
func (e *CommandError) Unwrap() error {
	return e.Cause
}

// NewError creates a structured command error.
func NewError(
	code ErrorCode,
	command string,
	message string,
) *CommandError {
	return &CommandError{
		Code:    code,
		Command: command,
		Message: message,
	}
}

// WrapError creates a structured command error with
// an underlying cause.
func WrapError(
	code ErrorCode,
	command string,
	message string,
	cause error,
) *CommandError {
	return &CommandError{
		Code:    code,
		Command: command,
		Message: message,
		Cause:   cause,
	}
}
