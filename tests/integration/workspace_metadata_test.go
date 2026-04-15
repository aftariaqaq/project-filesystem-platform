package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWorkspaceSnapshotCarriesPolicyVersion(t *testing.T) {
	db := newTestDB(t)
	applyMigrations(t, db)
	srv := newControlPlaneServerWithDB(t, db)

	projectID := createProject(t, srv, "workspace-meta-project")
	initWorkspaceTemplate(t, srv, projectID, sampleTemplate())

	snapshot := fetchLatestSnapshot(t, db, projectID)
	if snapshot.PolicyVersionID == "" {
		t.Fatal("expected policy_version_id on workspace snapshot")
	}
	if snapshot.RootTreeRef != "/workspace" {
		t.Fatalf("expected root_tree_ref /workspace, got %s", snapshot.RootTreeRef)
	}
}

type snapshotRow struct {
	SnapshotID      string
	PolicyVersionID string
	RootTreeRef     string
}

func fetchLatestSnapshot(t *testing.T, db *pgxpool.Pool, projectID string) snapshotRow {
	t.Helper()

	var row snapshotRow
	if err := db.QueryRow(context.Background(), `
		select snapshot_id, policy_version_id, root_tree_ref
		from workspace_snapshots
		where project_id = $1
		order by created_at desc
		limit 1
	`, projectID).Scan(&row.SnapshotID, &row.PolicyVersionID, &row.RootTreeRef); err != nil {
		t.Fatalf("query snapshot: %v", err)
	}

	return row
}