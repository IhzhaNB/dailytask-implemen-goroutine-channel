package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository struct untuk grouping semua repository
type Repository struct {
	RepositoryCar *RepositoryCar
}

func NewRepository(db *pgxpool.Pool) Repository {
	return Repository{
		RepositoryCar: NewRepositoryCar(db),
	}
}
