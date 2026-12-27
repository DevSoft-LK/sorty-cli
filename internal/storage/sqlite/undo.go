package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path"
	"time"

	fs "github.com/DevSoft-LK/sorty-cli/internal/filesystem"
)

func (w *Workspace) UndoSort(ctx context.Context) (fs.UndoResult, error) {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return fs.UndoResult{}, err
	}
	defer tx.Rollback()
	result, err := restoreSort(ctx, tx)
	if err != nil {
		return fs.UndoResult{}, err
	}
	if err = tx.Commit(); err != nil {
		return fs.UndoResult{}, err
	}
	return result, nil
}

func restoreSort(ctx context.Context, tx *sql.Tx) (fs.UndoResult, error) {
	var result fs.UndoResult
	var source fs.NodeID
	err := tx.QueryRowContext(ctx, `SELECT source_id,source_path,(SELECT count(*) FROM last_sort_files)
		FROM last_sort WHERE id=1 AND undone_ns IS NULL`).Scan(&source, &result.Dir, &result.Restored)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	dir, err := lookup(ctx, tx, result.Dir)
	if err != nil {
		return result, err
	}
	conflict := fs.NewError(fs.ErrUndoConflict, "undo", result.Dir, "a sorted entry changed or an original name is occupied. Nothing restored.")
	if !dir.IsDirectory() || dir.ID != source || result.Restored == 0 {
		return result, conflict
	}

	// Only move the exact entries recorded by the sort. Any skipped row
	// invalidates the whole transaction, including earlier restored files.
	now := time.Now().UTC().UnixNano()
	update, err := tx.ExecContext(ctx, `UPDATE nodes AS f
		SET parent_id=?, modified_ns=max(f.modified_ns,?)
		FROM last_sort_files AS m JOIN nodes AS d ON d.id=m.folder_id
		WHERE f.id=m.file_id AND f.kind='file' AND f.name=m.name
		  AND f.parent_id=d.id AND f.modified_ns=m.modified_ns
		  AND d.kind='directory' AND d.name=m.folder_name AND d.parent_id=?
		  AND NOT EXISTS (SELECT 1 FROM nodes AS sibling
		                  WHERE sibling.parent_id=? AND sibling.name_key=f.name_key)`, source, now, source, source)
	if err != nil {
		return result, err
	}
	count, err := update.RowsAffected()
	if err != nil {
		return result, err
	}
	if count != result.Restored {
		return result, conflict
	}
	rows, err := tx.QueryContext(ctx, `DELETE FROM nodes
		WHERE parent_id=? AND kind='directory'
		  AND id IN (SELECT folder_id FROM last_sort_files WHERE created_folder=1)
		  AND NOT EXISTS (SELECT 1 FROM nodes AS child WHERE child.parent_id=nodes.id)
		RETURNING name`, source)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return result, err
		}
		result.RemovedFolders = append(result.RemovedFolders, path.Join(result.Dir, name))
	}
	if err = rows.Err(); err != nil {
		return result, err
	}
	if err = rows.Close(); err != nil {
		return result, err
	}
	_, err = tx.ExecContext(ctx, "UPDATE last_sort SET undone_ns=? WHERE id=1", now)
	return result, err
}
