package filesystem

import "context"

const (
	ErrNotFound      ErrorCode = "not_found"
	ErrAlreadyExists ErrorCode = "already_exists"
	ErrNotDirectory  ErrorCode = "not_directory"
	ErrNotFile       ErrorCode = "not_file"
	ErrStalePreview  ErrorCode = "stale_preview"
	ErrUndoConflict  ErrorCode = "undo_conflict"
)

type UndoResult struct {
	Dir            string
	Restored       int64
	RemovedFolders []string
}

// MoveBatch describes a reviewed set of moves within one virtual directory.
type MoveBatch struct {
	Dir      string
	Snapshot []Node
	Groups   []MoveGroup
}

type MoveGroup struct {
	Folder string
	New    bool
	Files  []string
}

// Store works only with virtual paths. ResolvePath handles relative navigation.
type Store interface {
	DirectoryPath(context.Context, string) (string, error)
	Stat(context.Context, string) (Node, error)
	List(context.Context, string) ([]Node, error)
	Mkdir(context.Context, string) (Node, error)
	CreateFile(context.Context, string, []byte) (Node, error)
	ReadFile(context.Context, string) ([]byte, error)
	MoveFiles(context.Context, MoveBatch) error
	UndoSort(context.Context) (UndoResult, error)
}
