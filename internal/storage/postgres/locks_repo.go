package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type LocksRepo struct {
	db *pgxpool.Pool
}

func NewLocksRepo(db *pgxpool.Pool) LocksRepo {
	return LocksRepo{db: db}
}