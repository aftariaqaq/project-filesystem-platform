package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestReadCurrentFileByPath(t *testing.T) {
	ctx := newSeededProject(t)

	file := getFileByPath(t, ctx.Handler, ctx.ProjectID, "/workspace/工勘/结构化数据/site-A.json")
	if file.Path != "/workspace/工勘/结构化数据/site-A.json" {
		t.Fatalf("unexpected path: %s", file.Path)
	}
	if file.FileVersionID == "" {
		t.Fatal("expected file_version_id")
	}
}

func TestRequiredLockBlocksCommit(t *testing.T) {
	ctx := newProjectContextWithTemplate(t, true)

	contentRef := uploadObject(t, ctx.Handler, ctx.ProjectID, []byte(`{"name":"site-a"}`))
	resp := commitUpdateRequest(t, ctx.Handler, ctx.ProjectID, ctx.BaseSnapshotID, contentRef)
	if resp.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode lock required response: %v", err)
	}
	if body.Error.Code != "lock_required" {
		t.Fatalf("expected lock_required, got %s", body.Error.Code)
	}
}

func TestAcquireRenewReleaseLock(t *testing.T) {
	ctx := newSeededProject(t)

	lock := acquireLock(t, ctx.Handler, ctx.ProjectID, "/workspace/工勘/结构化数据/site-A.json")
	if lock.LockID == "" || lock.Token == "" {
		t.Fatal("expected lock id and token")
	}

	renewed := renewLock(t, ctx.Handler, ctx.ProjectID, lock.LockID, lock.Token)
	if !renewed.Renewed {
		t.Fatal("expected renew to succeed")
	}

	released := releaseLock(t, ctx.Handler, ctx.ProjectID, lock.LockID, lock.Token)
	if !released.Released {
		t.Fatal("expected release to succeed")
	}
}

type fileByPathResponse struct {
	Path          string `json:"path"`
	FileVersionID string `json:"file_version_id"`
}

type lockResponse struct {
	LockID string `json:"lock_id"`
	Token  string `json:"token"`
}

type renewResponse struct {
	Renewed bool `json:"renewed"`
}

type releaseResponse struct {
	Released bool `json:"released"`
}

func newSeededProject(t *testing.T) projectContext {
	t.Helper()

	ctx := newProjectContextWithTemplate(t, false)
	contentRef := uploadObject(t, ctx.Handler, ctx.ProjectID, []byte(`{"name":"site-a"}`))
	commit := commitUpdate(t, ctx, contentRef, ctx.BaseSnapshotID)
	ctx.BaseSnapshotID = commit.ResultSnapshotID
	return ctx
}

func newProjectContextWithTemplate(t *testing.T, requiredLock bool) projectContext {
	t.Helper()

	db := newTestDB(t)
	applyMigrations(t, db)
	handler := newControlPlaneServerWithDB(t, db)
	projectID := createProject(t, handler, "read-lock-project")
	template := sampleTemplate()
	if requiredLock {
		nodes := template["workspace_template"].(map[string]any)["nodes"].([]map[string]any)
		children := nodes[0]["children"].([]map[string]any)
		children[0]["policies"].(map[string]any)["lock_policy"] = "required"
	}
	initWorkspaceTemplate(t, handler, projectID, template)
	base := fetchLatestSnapshot(t, db, projectID)

	return projectContext{
		DB:             db,
		Handler:        handler,
		ProjectID:      projectID,
		BaseSnapshotID: base.SnapshotID,
	}
}

func getFileByPath(t *testing.T, handler http.Handler, projectID, filePath string) fileByPathResponse {
	t.Helper()

	resp := dataPlaneRequest(t, handler, http.MethodGet, "/projects/"+projectID+"/files/by-path?path="+filePath, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body fileByPathResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode file by path response: %v", err)
	}
	return body
}

func acquireLock(t *testing.T, handler http.Handler, projectID, filePath string) lockResponse {
	t.Helper()

	resp := dataPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/locks", map[string]any{
		"path":        filePath,
		"owner_user":  "designer.li",
		"owner_agent": "designer.li.agent",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body lockResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode acquire lock response: %v", err)
	}
	return body
}

func renewLock(t *testing.T, handler http.Handler, projectID, lockID, token string) renewResponse {
	t.Helper()

	resp := dataPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/locks/"+lockID+"/renew", map[string]any{
		"token": token,
	})
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body renewResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode renew response: %v", err)
	}
	return body
}

func releaseLock(t *testing.T, handler http.Handler, projectID, lockID, token string) releaseResponse {
	t.Helper()

	resp := dataPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/locks/"+lockID+"/release", map[string]any{
		"token": token,
	})
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body releaseResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode release response: %v", err)
	}
	return body
}
