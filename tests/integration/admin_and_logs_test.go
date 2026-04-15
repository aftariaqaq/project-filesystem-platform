package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCommitCreatesDeferredLogWork(t *testing.T) {
	ctx := newSeededProject(t)

	contentRef := uploadObject(t, ctx.Handler, ctx.ProjectID, []byte(`{"name":"site-b"}`))
	_ = commitUpdate(t, ctx, contentRef, ctx.BaseSnapshotID)

	job := waitForJobType(t, ctx.DB, ctx.ProjectID, "workspace_commit_logged")
	if job.Status != "done" {
		t.Fatalf("expected outbox job to finish, got %s", job.Status)
	}
	if latestLogRunType(t, ctx.DB, ctx.ProjectID) != "workspace_commit" {
		t.Fatal("expected workspace_commit log run")
	}
}

func TestSkillSubmissionUpdatesIndexesAsynchronously(t *testing.T) {
	ctx := newCollectionContext(t)

	result := submitSkill(t, ctx.Handler, ctx.ProjectID, sampleSkillManifest("ls-async", "tree-sha256:async"))
	if !result.Accepted {
		t.Fatal("expected accepted submission")
	}

	job := waitForJobType(t, ctx.DB, ctx.ProjectID, "skill_submission_received")
	if job.Status != "done" {
		t.Fatalf("expected outbox job to finish, got %s", job.Status)
	}
	if countSkillIndexes(t, ctx.DB, ctx.ProjectID) == 0 {
		t.Fatal("expected skill indexes to be materialized")
	}
}

func TestAdminCanForceReleaseLock(t *testing.T) {
	ctx := newSeededProject(t)

	lock := acquireLock(t, ctx.Handler, ctx.ProjectID, "/workspace/工勘/结构化数据/site-A.json")
	resp := adminRequest(t, ctx.Handler, http.MethodPost, "/admin/projects/"+ctx.ProjectID+"/locks/"+lock.LockID+"/force-release", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if activeLockCount(t, ctx.DB, ctx.ProjectID, "/workspace/工勘/结构化数据/site-A.json") != 0 {
		t.Fatal("expected active lock to be force released")
	}
}

func TestAdminCanCreateExceptionACL(t *testing.T) {
	ctx := newCollectionContext(t)

	resp := adminRequest(t, ctx.Handler, http.MethodPost, "/admin/projects/"+ctx.ProjectID+"/exception-acls", map[string]any{
		"path":         "/workspace/工勘",
		"subject_type": "user",
		"subject":      "expert.wang",
		"permissions":  []string{"write"},
		"effect":       "allow",
		"reason":       "项目阶段性校核需要",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}
	if countExceptionACLs(t, ctx.DB, ctx.ProjectID) == 0 {
		t.Fatal("expected exception acl record")
	}
}

type jobRow struct {
	JobID  string
	Status string
}

func adminRequest(t *testing.T, handler http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal admin payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Authorization", "Bearer admin-token")
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func waitForJobType(t *testing.T, db *pgxpool.Pool, projectID, jobType string) jobRow {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var row jobRow
		err := db.QueryRow(context.Background(), `
			select job_id, status
			from jobs
			where project_id = $1 and job_type = $2
			order by created_at desc
			limit 1
		`, projectID, jobType).Scan(&row.JobID, &row.Status)
		if err == nil {
			return row
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("timed out waiting for job type %s", jobType)
	return jobRow{}
}

func latestLogRunType(t *testing.T, db *pgxpool.Pool, projectID string) string {
	t.Helper()

	var runType string
	if err := db.QueryRow(context.Background(), `
		select run_type
		from log_runs
		where project_id = $1
		order by created_at desc
		limit 1
	`, projectID).Scan(&runType); err != nil {
		t.Fatalf("query log run: %v", err)
	}
	return runType
}

func countSkillIndexes(t *testing.T, db *pgxpool.Pool, projectID string) int {
	t.Helper()

	var count int
	if err := db.QueryRow(context.Background(), `
		select count(*)
		from skill_indexes
		where project_id = $1
	`, projectID).Scan(&count); err != nil {
		t.Fatalf("count skill indexes: %v", err)
	}
	return count
}

func activeLockCount(t *testing.T, db *pgxpool.Pool, projectID, filePath string) int {
	t.Helper()

	var count int
	if err := db.QueryRow(context.Background(), `
		select count(*)
		from file_locks
		where project_id = $1 and path = $2 and status = 'active'
	`, projectID, filePath).Scan(&count); err != nil {
		t.Fatalf("count active locks: %v", err)
	}
	return count
}

func countExceptionACLs(t *testing.T, db *pgxpool.Pool, projectID string) int {
	t.Helper()

	var count int
	if err := db.QueryRow(context.Background(), `
		select count(*)
		from exception_acls
		where project_id = $1
	`, projectID).Scan(&count); err != nil {
		t.Fatalf("count exception acls: %v", err)
	}
	return count
}