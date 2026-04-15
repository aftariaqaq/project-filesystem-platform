package logs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
)

var runCounter uint64

type Service struct{}

func NewService() Service {
	return Service{}
}

func (s Service) MaterializeCommitRunTx(ctx context.Context, tx pgx.Tx, projectID string, payload map[string]any) error {
	runID := fmt.Sprintf("run-%d-%d", time.Now().UnixNano(), atomic.AddUint64(&runCounter, 1))
	manifest, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		insert into log_runs (run_id, project_id, run_type, status, manifest_body, created_at, finished_at)
		values ($1, $2, 'workspace_commit', 'success', $3::jsonb, now(), now())
	`, runID, projectID, manifest); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		insert into log_indexes (index_key, project_id, index_name, index_body, updated_at)
		values ($1, $2, 'runs', $3::jsonb, now())
		on conflict (index_key) do update
		set index_body = excluded.index_body, updated_at = now()
	`, projectID+":runs", projectID, manifest); err != nil {
		return err
	}

	return nil
}