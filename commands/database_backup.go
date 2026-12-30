package commands

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/database/migrations"
)

// DatabaseBackup copies the database before an update changes it.
type DatabaseBackup struct{}

func (*DatabaseBackup) Name() string { return "database:backup" }
func (*DatabaseBackup) Description() string {
	return "Copy the database to storage/backups if there are migrations to run"
}

func (*DatabaseBackup) Run(ctx context.Context, c *console.Console) error {
	next, err := NextMigration(ctx)
	if err != nil || next == "" {
		return err
	}

	folder := filepath.Join("storage", "backups")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	// The name is that of the next migration, so an update that keeps failing and starting again
	// makes one copy and not hundreds.
	path := filepath.Join(folder, "before-"+next+".sqlite")
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// Renaming it at the end means that a copy with this name is always complete.
	unfinished := path + ".unfinished"
	if err := os.Remove(unfinished); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if _, err := db.Exec(ctx, "vacuum into ?", unfinished); err != nil {
		return err
	}
	if err := os.Rename(unfinished, path); err != nil {
		return err
	}
	c.Line("Saved a copy of the database: " + path)

	return nil
}

// NextMigration returns the first migration that an existing database still needs, or "" when it's
// up to date or new.
func NextMigration(ctx context.Context) (string, error) {
	installed, err := db.Table("sqlite_master").WhereEq("type", "table").WhereEq("name", "migrations").Exists(ctx)
	if err != nil || !installed {
		return "", err
	}
	done, err := db.Table("migrations").Pluck[string](ctx, "migration")
	if err != nil || len(done) == 0 {
		return "", err
	}
	for _, migration := range migrations.All {
		if !slices.Contains(done, migration.Name) {
			return migration.Name, nil
		}
	}

	return "", nil
}
