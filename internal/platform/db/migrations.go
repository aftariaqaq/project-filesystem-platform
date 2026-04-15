package db

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	dbmigrations "github.com/minghao/project-filesystem-platform/db/migrations"
	"github.com/jackc/pgx/v5/pgconn"
)

type migrationExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

func ApplyEmbeddedMigrations(ctx context.Context, exec migrationExecutor) error {
	return ApplyMigrations(ctx, exec, dbmigrations.Files)
}

func ApplyMigrations(ctx context.Context, exec migrationExecutor, migrationsFS fs.FS) error {
	entries, err := fs.ReadDir(migrationsFS, ".")
	if err != nil {
		return err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		statement, err := fs.ReadFile(migrationsFS, name)
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(statement)) == "" {
			continue
		}
		if _, err := exec.Exec(ctx, string(statement)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}

	return nil
}