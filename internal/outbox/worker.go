package outbox

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	jobservice "github.com/minghao/project-filesystem-platform/internal/jobs"
	logservice "github.com/minghao/project-filesystem-platform/internal/logs"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
)

type Worker struct {
	db   *pgxpool.Pool
	jobs jobservice.Service
	logs logservice.Service
}

func NewWorker(db *pgxpool.Pool) *Worker {
	return &Worker{
		db:   db,
		jobs: jobservice.NewService(db),
		logs: logservice.NewService(),
	}
}

func (w *Worker) RunPending(ctx context.Context) error {
	rows, err := w.db.Query(ctx, `
		select event_id
		from outbox_events
		where status = 'pending' and available_at <= now()
		order by created_at
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var eventIDs []string
	for rows.Next() {
		var eventID string
		if err := rows.Scan(&eventID); err != nil {
			return err
		}
		eventIDs = append(eventIDs, eventID)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, eventID := range eventIDs {
		if err := w.processEvent(ctx, eventID); err != nil {
			return err
		}
	}
	return nil
}

func (w *Worker) processEvent(ctx context.Context, eventID string) error {
	return platformdb.WithTx(ctx, w.db, func(tx pgx.Tx) error {
		var projectID, eventType string
		var payloadJSON []byte
		err := tx.QueryRow(ctx, `
			update outbox_events
			set status = 'processing', attempt_count = attempt_count + 1
			where event_id = $1 and status = 'pending'
			returning project_id, event_type, payload_json
		`, eventID).Scan(&projectID, &eventType, &payloadJSON)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}

		jobID := "job-" + eventID
		if err := w.jobs.UpsertRunningTx(ctx, tx, jobID, projectID, eventType); err != nil {
			return err
		}

		var payload map[string]any
		if err := json.Unmarshal(payloadJSON, &payload); err != nil {
			_ = w.jobs.FailTx(ctx, tx, jobID, err.Error())
			return err
		}

		switch eventType {
		case "workspace_commit_logged":
			if err := w.logs.MaterializeCommitRunTx(ctx, tx, projectID, payload); err != nil {
				_ = w.jobs.FailTx(ctx, tx, jobID, err.Error())
				return err
			}
		case "skill_submission_received":
			if err := materializeSkillIndexesTx(ctx, tx, projectID, payload); err != nil {
				_ = w.jobs.FailTx(ctx, tx, jobID, err.Error())
				return err
			}
		}

		if _, err := tx.Exec(ctx, `
			update outbox_events
			set status = 'done', processed_at = now()
			where event_id = $1
		`, eventID); err != nil {
			return err
		}

		return w.jobs.CompleteTx(ctx, tx, jobID)
	})
}

func materializeSkillIndexesTx(ctx context.Context, tx pgx.Tx, projectID string, payload map[string]any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		insert into skill_indexes (index_key, project_id, index_name, index_body, updated_at)
		values ($1, $2, 'by-local-skill-id', $3::jsonb, now())
		on conflict (index_key) do update
		set index_body = excluded.index_body, updated_at = now()
	`, projectID+":by-local-skill-id", projectID, payloadJSON); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		insert into collection_reports (report_id, project_id, report_type, report_body, created_at)
		values ($1, $2, 'collection-summary', $3::jsonb, now())
	`, "report-"+projectID, projectID, payloadJSON); err != nil {
		return err
	}

	return nil
}