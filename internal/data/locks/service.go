package locks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var lockCounter uint64

type Service struct {
	db *pgxpool.Pool
}

type AcquireRequest struct {
	Path       string `json:"path"`
	OwnerUser  string `json:"owner_user"`
	OwnerAgent string `json:"owner_agent"`
}

type Lock struct {
	LockID    string    `json:"lock_id"`
	Path      string    `json:"path"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) Acquire(ctx context.Context, projectID string, req AcquireRequest) (*Lock, error) {
	if strings.TrimSpace(projectID) == "" || strings.TrimSpace(req.Path) == "" {
		return nil, errors.New("project_id and path are required")
	}

	lock := &Lock{
		LockID:    nextLockID("lk"),
		Path:      req.Path,
		Token:     nextLockID("tok"),
		ExpiresAt: time.Now().Add(60 * time.Minute),
	}

	_, err := s.db.Exec(ctx, `
		insert into file_locks (
			lock_id, project_id, path, owner_user, owner_agent, token, expires_at
		) values ($1, $2, $3, $4, $5, $6, $7)
	`, lock.LockID, projectID, req.Path, req.OwnerUser, req.OwnerAgent, lock.Token, lock.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return lock, nil
}

func (s Service) Renew(ctx context.Context, projectID, lockID, token string) error {
	result, err := s.db.Exec(ctx, `
		update file_locks
		set expires_at = now() + interval '60 minutes'
		where project_id = $1 and lock_id = $2 and token = $3 and status = 'active'
	`, projectID, lockID, token)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("lock not found")
	}
	return nil
}

func (s Service) Release(ctx context.Context, projectID, lockID, token string) error {
	result, err := s.db.Exec(ctx, `
		update file_locks
		set status = 'released', released_at = now()
		where project_id = $1 and lock_id = $2 and token = $3 and status = 'active'
	`, projectID, lockID, token)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("lock not found")
	}
	return nil
}

func nextLockID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, atomic.AddUint64(&lockCounter, 1))
}