package filesystem

import "context"

const (
	ErrNotFound      ErrorCode = "not_found"
	ErrAlreadyExists ErrorCode = "already_exists"
	ErrNotDirectory  ErrorCode = "not_directory"
	ErrNotFile       ErrorCode = "not_file"
)

// Store works only with virtual paths. ResolvePath handles relative navigation.
type Store interface {
	DirectoryPath(context.Context, string) (string, error)
	Stat(context.Context, string) (Node, error)
	List(context.Context, string) ([]Node, error)
	Mkdir(context.Context, string) (Node, error)
	CreateFile(context.Context, string, []byte) (Node, error)
	ReadFile(context.Context, string) ([]byte, error)
}
