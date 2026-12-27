package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path"
	"strings"
	"time"
	"unicode"

	fs "github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

// Use a stable representative of each Unicode simple-fold cycle. SQLite's
// built-in NOCASE only folds ASCII. The original name is always retained.
func nameKey(s string) string {
	return strings.Map(func(r rune) rune {
		key := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			key = min(key, next)
		}
		return key
	}, s)
}

const metadata = "SELECT id,COALESCE(parent_id,0),name,kind,size,created_ns,modified_ns FROM nodes "

func scanNode(row interface{ Scan(...any) error }) (fs.Node, error) {
	var n fs.Node
	var created, modified int64
	if err := row.Scan(&n.ID, &n.ParentID, &n.Name, &n.Kind, &n.Size, &created, &modified); err != nil {
		return fs.Node{}, err
	}
	n.CreatedAt = time.Unix(0, created).UTC()
	n.ModifiedAt = time.Unix(0, modified).UTC()
	return n, n.Validate()
}

type queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func lookup(ctx context.Context, q queryer, input string) (fs.Node, error) {
	n, _, err := resolveNode(ctx, q, input)
	return n, err
}

// DirectoryPath returns the stored spelling of every path component.
func (w *Workspace) DirectoryPath(ctx context.Context, input string) (string, error) {
	n, full, err := resolveNode(ctx, w.db, input)
	if err != nil {
		return "", err
	}
	if !n.IsDirectory() {
		return "", fs.NewError(fs.ErrNotDirectory, "cd", input, "expected a folder")
	}
	return full, nil
}

func resolveNode(ctx context.Context, q queryer, input string) (fs.Node, string, error) {
	full, err := fs.ResolvePath("/", input)
	if err != nil {
		return fs.Node{}, "", err
	}
	n, err := scanNode(q.QueryRowContext(ctx, metadata+"WHERE id=1 AND parent_id IS NULL"))
	if err != nil || full == "/" {
		return n, full, err
	}
	var canonical strings.Builder
	for part := range strings.SplitSeq(full[1:], "/") {
		if !n.IsDirectory() {
			return fs.Node{}, "", fs.NewError(fs.ErrNotDirectory, "lookup", input, "expected a folder")
		}
		if err = fs.ValidateName(part); err != nil {
			return fs.Node{}, "", err
		}
		n, err = scanNode(q.QueryRowContext(ctx, metadata+"WHERE parent_id=? AND name_key=?", n.ID, nameKey(part)))
		if errors.Is(err, sql.ErrNoRows) {
			return fs.Node{}, "", fs.NewError(fs.ErrNotFound, "lookup", input, "entry not found")
		}
		if err != nil {
			return fs.Node{}, "", err
		}
		canonical.WriteString("/")
		canonical.WriteString(n.Name)
	}
	return n, canonical.String(), nil
}

func (w *Workspace) Stat(ctx context.Context, input string) (fs.Node, error) {
	return lookup(ctx, w.db, input)
}

func (w *Workspace) List(ctx context.Context, input string) ([]fs.Node, error) {
	dir, err := w.Stat(ctx, input)
	if err != nil {
		return nil, err
	}
	if !dir.IsDirectory() {
		return nil, fs.NewError(fs.ErrNotDirectory, "list", input, "expected a folder")
	}
	return children(ctx, w.db, dir.ID)
}

type rowsQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func children(ctx context.Context, q rowsQueryer, parent fs.NodeID) ([]fs.Node, error) {
	rows, err := q.QueryContext(ctx, metadata+"WHERE parent_id=? ORDER BY kind,name_key", parent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nodes []fs.Node
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}

func (w *Workspace) ReadFile(ctx context.Context, input string) ([]byte, error) {
	n, err := w.Stat(ctx, input)
	if err != nil {
		return nil, err
	}
	if !n.IsFile() {
		return nil, fs.NewError(fs.ErrNotFile, "read", input, "expected a file")
	}
	var data []byte
	err = w.db.QueryRowContext(ctx, "SELECT content FROM file_contents WHERE node_id=?", n.ID).Scan(&data)
	return data, err
}

func (w *Workspace) Mkdir(ctx context.Context, input string) (fs.Node, error) {
	return w.create(ctx, input, fs.KindDirectory, nil)
}

func (w *Workspace) CreateFile(ctx context.Context, input string, data []byte) (fs.Node, error) {
	return w.create(ctx, input, fs.KindFile, data)
}

func (w *Workspace) create(ctx context.Context, input string, kind fs.NodeKind, data []byte) (fs.Node, error) {
	full, err := fs.ResolvePath("/", input)
	if err != nil {
		return fs.Node{}, err
	}
	_, name := path.Split(input)
	if err = fs.ValidateName(name); err != nil {
		return fs.Node{}, err
	}
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return fs.Node{}, err
	}
	defer tx.Rollback()
	parent, err := lookup(ctx, tx, path.Dir(full))
	if err != nil {
		return fs.Node{}, err
	}
	if !parent.IsDirectory() {
		return fs.Node{}, fs.NewError(fs.ErrNotDirectory, "create", input, "parent must be a folder")
	}
	n, err := insert(ctx, tx, parent.ID, name, kind, data)
	if err != nil {
		return fs.Node{}, err
	}
	if err = tx.Commit(); err != nil {
		return fs.Node{}, err
	}
	return n, nil
}

func insert(ctx context.Context, tx *sql.Tx, parent fs.NodeID, name string, kind fs.NodeKind, data []byte) (fs.Node, error) {
	now := time.Now().UTC()
	result, err := tx.ExecContext(ctx, "INSERT INTO nodes(parent_id,name,name_key,kind,size,created_ns,modified_ns) VALUES(?,?,?,?,?,?,?) ON CONFLICT(parent_id,name_key) DO NOTHING", parent, name, nameKey(name), kind, len(data), now.UnixNano(), now.UnixNano())
	if err != nil {
		return fs.Node{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fs.Node{}, err
	}
	if count == 0 {
		return fs.Node{}, fs.NewError(fs.ErrAlreadyExists, "create", name, "name already in use")
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fs.Node{}, err
	}
	if kind == fs.KindFile {
		if data == nil {
			data = []byte{}
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO file_contents(node_id,content) VALUES(?,?)", id, data); err != nil {
			return fs.Node{}, err
		}
	}
	return fs.Node{ID: fs.NodeID(id), ParentID: parent, Name: name, Kind: kind, Size: int64(len(data)), CreatedAt: now, ModifiedAt: now}, nil
}
