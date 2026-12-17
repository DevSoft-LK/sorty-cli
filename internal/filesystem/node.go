// Package filesystem defines the entries in Sorty's virtual filesystem.
package filesystem

import (
	"errors"
	"strings"
	"time"
)

// NodeID is a positive identifier that remains stable across moves and renames.
type NodeID int64

const (
	// NoParent represents SQL NULL for the root's parent.
	NoParent NodeID = 0
	RootID   NodeID = 1
)

type NodeKind string

const (
	KindFile      NodeKind = "file"
	KindDirectory NodeKind = "directory"
)

// Node contains metadata for directory listings. File contents are read separately.
// Name preserves the original spelling. Paths are derived from parent links.
type Node struct {
	ID         NodeID
	ParentID   NodeID
	Name       string
	Kind       NodeKind
	Size       int64 // Bytes for files, zero for directories.
	CreatedAt  time.Time
	ModifiedAt time.Time
}

// NewRoot creates the virtual root using the supplied creation time.
func NewRoot(at time.Time) Node {
	at = at.UTC()
	return Node{ID: RootID, ParentID: NoParent, Name: "/", Kind: KindDirectory, CreatedAt: at, ModifiedAt: at}
}

func (n Node) IsRoot() bool      { return n.ID == RootID }
func (n Node) IsDirectory() bool { return n.Kind == KindDirectory }
func (n Node) IsFile() bool      { return n.Kind == KindFile }

// Validate checks a persisted entry in isolation. The storage layer must
// verify parent existence, directory ancestry and sibling name uniqueness.
func (n Node) Validate() error {
	switch {
	case n.ID <= 0:
		return errors.New("node ID must be positive")
	case n.IsRoot():
		if n.ParentID != NoParent || n.Name != "/" || !n.IsDirectory() {
			return errors.New("root must be a parentless directory named /")
		}
	case n.ParentID <= 0 || n.ParentID == n.ID:
		return errors.New("invalid parent ID")
	case n.Name == "" || n.Name == "." || n.Name == ".." || strings.ContainsAny(n.Name, "/\x00"):
		return errors.New("expected a single entry name")
	}
	switch {
	case !n.IsDirectory() && !n.IsFile():
		return errors.New("unknown node kind")
	case n.Size < 0 || (n.IsDirectory() && n.Size != 0):
		return errors.New("invalid node size")
	case n.CreatedAt.IsZero() || n.ModifiedAt.IsZero():
		return errors.New("node timestamps are required")
	case n.ModifiedAt.Before(n.CreatedAt):
		return errors.New("modification precedes creation")
	}
	return nil
}
