package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	collectionskills "github.com/minghao/project-filesystem-platform/internal/collection/skills"
)

type Uploader struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

func (u Uploader) Submit(ctx context.Context, projectID string, manifest collectionskills.SubmissionManifest) error {
	client := u.Client
	if client == nil {
		client = http.DefaultClient
	}

	body, err := json.Marshal(manifest)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/projects/%s/skills/submissions", u.BaseURL, projectID), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+u.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("submit skill failed: %s", resp.Status)
	}
	return nil
}