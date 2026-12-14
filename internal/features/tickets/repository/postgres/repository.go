package postgres

import "github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"

type TicketsRepository struct {
	pool postgres.Pool
}

func NewTicketsRepository(pool postgres.Pool) *TicketsRepository {
	return &TicketsRepository{
		pool: pool,
	}
}