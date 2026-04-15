package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type WorkspaceRepo struct {
	db *pgxpool.Pool
}

func NewWorkspaceRepo(db *pgxpool.Pool) WorkspaceRepo {
	return WorkspaceRepo{db: db}
}