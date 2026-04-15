package db

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestApplyMigrationsRunsSQLFilesInNameOrder(t *testing.T) {
	fsys := fstest.MapFS{
		"003_third.sql": {Data: []byte("select 3;")},
		"001_first.sql": {Data: []byte("select 1;")},
		"002_second.sql": {Data: []byte("select 2;")},
		"README.md":     {Data: []byte("ignore me")},
	}
	exec := &recordingMigrationExecutor{}

	if err := ApplyMigrations(context.Background(), exec, fsys); err != nil {
		t.Fatalf("ApplyMigrations returned error: %v", err)
	}

	if len(exec.statements) != 3 {
		t.Fatalf("expected 3 executed statements, got %d", len(exec.statements))
	}

	want := []string{"select 1;", "select 2;", "select 3;"}
	for i, expected := range want {
		if exec.statements[i] != expected {
			t.Fatalf("statement %d: want %q got %q", i, expected, exec.statements[i])
		}
	}
}

func TestApplyMigrationsReturnsExecutorError(t *testing.T) {
	fsys := fstest.MapFS{
		"001_first.sql": {Data: []byte("select 1;")},
	}
	exec := &recordingMigrationExecutor{err: context.DeadlineExceeded}

	err := ApplyMigrations(context.Background(), exec, fsys)
	if err == nil {
		t.Fatal("expected error")
	}
}

type recordingMigrationExecutor struct {
	statements []string
	err        error
}

func (r *recordingMigrationExecutor) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	r.statements = append(r.statements, sql)
	return pgconn.CommandTag{}, r.err
}