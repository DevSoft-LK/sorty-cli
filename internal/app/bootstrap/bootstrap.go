package bootstrap

import (
	"context"
	"fmt"
	"github.com/DevSoft-LK/sorty-cli/internal/storage/sqlite"
	"github.com/DevSoft-LK/sorty-cli/internal/terminal/shell"
	"os"
	"path/filepath"
)

func Run() error {
	base, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "DevSoft", "SortyCLI")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create application directory: %w", err)
	}
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(dir, "sorty.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	workspace, err := sqlite.Initialize(ctx, db)
	if err != nil {
		return fmt.Errorf("open virtual workspace: %w", err)
	}
	return shell.Run(workspace)
}
