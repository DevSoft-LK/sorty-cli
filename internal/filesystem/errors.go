package filesystem

import (
	"fmt"
	"io/fs"
)

// ErrorCode identifies a virtual filesystem failure independently of its message.
type ErrorCode string

const (
	ErrInvalidPath ErrorCode = "invalid_path"
	ErrInvalidName ErrorCode = "invalid_name"
)

// FileSystemError retains the original virtual input for structured handling.
type FileSystemError struct {
	Code    ErrorCode
	Op      string
	Path    string
	Message string
}

// NewError describes a failed operation on a virtual name or path.
func NewError(code ErrorCode, op, path, message string) *FileSystemError {
	return &FileSystemError{Code: code, Op: op, Path: path, Message: message}
}

func (e *FileSystemError) Error() string {
	return fmt.Sprintf("%s %q: %s", e.Op, e.Path, e.Message)
}

func (e *FileSystemError) Unwrap() error {
	switch e.Code {
	case ErrInvalidPath, ErrInvalidName:
		return fs.ErrInvalid
	default:
		return nil
	}
}
