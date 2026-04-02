package skills

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
)

var submissionCounter uint64

type Service struct {
	db *pgxpool.Pool
}

type SubmissionResult struct {
	SubmissionID string `json:"submission_id"`
	Accepted     bool   `json:"accepted"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) Submit(ctx context.Context, projectID string, manifest SubmissionManifest) (*SubmissionResult, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, errors.New("project_id is required")
	}
	if strings.TrimSpace(manifest.LocalSkillID) == "" || strings.TrimSpace(manifest.LocalRevisionHint) == "" {
		return nil, errors.New("local_skill_id and local_revision_hint are required")
	}

	result := &SubmissionResult{
		SubmissionID: nextSubmissionID("subm"),
		Accepted:     true,
	}
	manifest.ProjectID = projectID
	manifest.SubmissionID = result.SubmissionID
	duplicateKey := DuplicateKey(projectID, manifest)

	err := platformdb.WithTx(ctx, s.db, func(tx pgx.Tx) error {
		var existingID string
		err := tx.QueryRow(ctx, `
			select submission_id
			from skill_submissions
			where project_id = $1 and duplicate_key = $2
		`, projectID, duplicateKey).Scan(&existingID)
		if err == nil {
			result.SubmissionID = existingID
			result.Accepted = false
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		manifestJSON, err := json.Marshal(manifest)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into skill_submissions (
				submission_id, project_id, local_skill_id, skill_name, local_revision_hint,
				duplicate_key, manifest_body, package_ref, accepted
			) values ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, true)
		`, result.SubmissionID, projectID, manifest.LocalSkillID, manifest.SkillName, manifest.LocalRevisionHint, duplicateKey, manifestJSON, manifest.PackageName); err != nil {
			return err
		}

		eventID := nextSubmissionID("evt")
		payload, err := json.Marshal(map[string]any{
			"submission_id": result.SubmissionID,
			"project_id":    projectID,
		})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into outbox_events (event_id, project_id, event_type, payload_json, status)
			values ($1, $2, $3, $4::jsonb, 'pending')
		`, eventID, projectID, "skill_submission_received", payload); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func nextSubmissionID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), atomic.AddUint64(&submissionCounter, 1))
}
