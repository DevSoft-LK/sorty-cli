package sqlite

import (
	"context"
	"slices"
	"time"

	fs "github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

// MoveFiles preserves node IDs and contents. Every target is a direct child
// of the reviewed folder. A late collision rolls back the entire batch.
func (w *Workspace) MoveFiles(ctx context.Context, batch fs.MoveBatch) error {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	dir, canonical, err := resolveNode(ctx, tx, batch.Dir)
	if err != nil {
		return err
	}
	current, err := children(ctx, tx, dir.ID)
	if err != nil {
		return err
	}
	stale := fs.NewError(fs.ErrStalePreview, "organize", batch.Dir, "folder changed or destination occupied. Run sot again.")
	if !dir.IsDirectory() || !slices.Equal(current, batch.Snapshot) {
		return stale
	}
	entries := make(map[string]fs.Node, len(current))
	for _, n := range current {
		entries[n.Name] = n
	}
	now := time.Now().UTC().UnixNano()
	// Replace the previous journal only if the entire new sort commits.
	if _, err = tx.ExecContext(ctx, "DELETE FROM last_sort_files"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO last_sort(id,source_id,source_path,sorted_ns) VALUES(1,?,?,?)", dir.ID, canonical, now); err != nil {
		return err
	}
	moved := 0
	for _, group := range batch.Groups {
		if err := fs.ValidateName(group.Folder); err != nil {
			return err
		}
		target, exists := entries[group.Folder]
		if group.New {
			if exists {
				return stale
			}
			target, err = insert(ctx, tx, dir.ID, group.Folder, fs.KindDirectory, nil)
			if err != nil {
				return err
			}
		} else if !target.IsDirectory() {
			return stale
		}
		for _, name := range group.Files {
			file := entries[name]
			if !file.IsFile() {
				return stale
			}
			result, err := tx.ExecContext(ctx, `UPDATE nodes
				SET parent_id=?, modified_ns=max(modified_ns, ?)
				WHERE id=? AND parent_id=? AND NOT EXISTS
				(SELECT 1 FROM nodes WHERE parent_id=? AND name_key=?)`,
				target.ID, now, file.ID, dir.ID, target.ID, nameKey(name))
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if count != 1 {
				return stale
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO last_sort_files
				(file_id,name,folder_id,folder_name,created_folder,modified_ns)
				VALUES(?,?,?,?,?,?)`, file.ID, file.Name, target.ID, target.Name, group.New, max(now, file.ModifiedAt.UnixNano())); err != nil {
				return err
			}
			moved++
		}
	}
	if moved == 0 {
		return stale
	}
	return tx.Commit()
}
