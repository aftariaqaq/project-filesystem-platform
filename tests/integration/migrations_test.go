package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
)

var testDBCounter uint64

func TestSchemaCreatesCoreTables(t *testing.T) {
	db := newTestDB(t)
	applyMigrations(t, db)

	assertTableExists(t, db, "projects")
	assertTableExists(t, db, "workspace_snapshots")
	assertTableExists(t, db, "skill_submissions")
	assertTableExists(t, db, "outbox_events")
}

func newTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx := context.Background()
	adminDSN := testAdminDSN()
	adminDB, err := platformdb.Open(ctx, adminDSN)
	if err != nil {
		t.Fatalf("open admin db: %v", err)
	}
	t.Cleanup(adminDB.Close)

	dbName := fmt.Sprintf("platform_test_%d_%d", time.Now().UnixNano(), atomic.AddUint64(&testDBCounter, 1))
	if _, err := adminDB.Exec(ctx, "create database "+dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}

	testDSN := testDatabaseDSN(dbName)
	testDB, err := platformdb.Open(ctx, testDSN)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}

	t.Cleanup(func() {
		testDB.Close()
		if _, err := adminDB.Exec(ctx, "drop database if exists "+dbName+" with (force)"); err != nil {
			t.Fatalf("drop database: %v", err)
		}
	})

	return testDB
}

func applyMigrations(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()
	files, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("expected migration files")
	}

	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}

		if _, err := db.Exec(ctx, string(content)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}
}

func assertTableExists(t *testing.T, db *pgxpool.Pool, table string) {
	t.Helper()

	var found string
	query := `select coalesce(to_regclass($1)::text, '')`
	if err := db.QueryRow(context.Background(), query, table).Scan(&found); err != nil {
		t.Fatalf("query table %s: %v", table, err)
	}
	if found == "" || !strings.HasSuffix(found, table) {
		t.Fatalf("expected table %s to exist, got %q", table, found)
	}
}

func testAdminDSN() string {
	if value := os.Getenv("PLATFORM_TEST_ADMIN_DSN"); value != "" {
		return value
	}
	return "postgres://platform:platform@127.0.0.1:9425/postgres?sslmode=disable"
}

func testDatabaseDSN(dbName string) string {
	if template := os.Getenv("PLATFORM_TEST_DATABASE_DSN_TEMPLATE"); template != "" {
		return fmt.Sprintf(template, dbName)
	}
	return fmt.Sprintf("postgres://platform:platform@127.0.0.1:9425/%s?sslmode=disable", dbName)
}