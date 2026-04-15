package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type LogsRepo struct {
	db *pgxpool.Pool
}

func NewLogsRepo(db *pgxpool.Pool) LogsRepo {
	return LogsRepo{db: db}
}