package projects

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
)

type Service struct {
	db *pgxpool.Pool
}

type CreateProjectRequest struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
}

type Project struct {
	ProjectID string    `json:"project_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) CreateProject(ctx context.Context, req CreateProjectRequest) (*Project, error) {
	req.ProjectID = strings.TrimSpace(req.ProjectID)
	req.Name = strings.TrimSpace(req.Name)
	if req.ProjectID == "" || req.Name == "" {
		return nil, errors.New("project_id and name are required")
	}

	project := &Project{
		ProjectID: req.ProjectID,
		Name:      req.Name,
	}

	err := platformdb.WithTx(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into projects (project_id, name)
			values ($1, $2)
		`, project.ProjectID, project.Name); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into project_heads (project_id)
			values ($1)
			on conflict (project_id) do nothing
		`, project.ProjectID); err != nil {
			return err
		}

		return tx.QueryRow(ctx, `
			select project_id, name, created_at
			from projects
			where project_id = $1
		`, project.ProjectID).Scan(&project.ProjectID, &project.Name, &project.CreatedAt)
	})
	if err != nil {
		return nil, err
	}

	return project, nil
}