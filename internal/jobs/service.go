package jobs

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

type Job struct {
	JobID   string `json:"job_id"`
	Status  string `json:"status"`
	JobType string `json:"job_type"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) UpsertRunningTx(ctx context.Context, tx pgx.Tx, jobID, projectID, jobType string) error {
	_, err := tx.Exec(ctx, `
		insert into jobs (job_id, project_id, job_type, status, progress)
		values ($1, $2, $3, 'running', 10)
		on conflict (job_id) do update
		set status = 'running', progress = 10, updated_at = now()
	`, jobID, projectID, jobType)
	return err
}

func (s Service) CompleteTx(ctx context.Context, tx pgx.Tx, jobID string) error {
	_, err := tx.Exec(ctx, `
		update jobs
		set status = 'done', progress = 100, updated_at = now()
		where job_id = $1
	`, jobID)
	return err
}

func (s Service) FailTx(ctx context.Context, tx pgx.Tx, jobID, message string) error {
	_, err := tx.Exec(ctx, `
		update jobs
		set status = 'failed', error_text = $2, updated_at = now()
		where job_id = $1
	`, jobID, message)
	return err
}

func (s Service) Get(ctx context.Context, jobID string) (*Job, error) {
	job := &Job{}
	err := s.db.QueryRow(ctx, `
		select job_id, status, job_type
		from jobs
		where job_id = $1
	`, jobID).Scan(&job.JobID, &job.Status, &job.JobType)
	if err != nil {
		return nil, err
	}
	return job, nil
}