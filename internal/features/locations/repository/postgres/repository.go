package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

type LocationsRepository struct {
	pool postgres.Pool
}

func NewLocationsRepository(pool postgres.Pool) *LocationsRepository {
	return &LocationsRepository{pool: pool}
}

func (r *LocationsRepository) List(ctx context.Context) ([]domain.Location, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(ctx, `SELECT id, name, description FROM locations ORDER BY id;`)
	if err != nil {
		return nil, fmt.Errorf("select locations: %w", err)
	}
	defer rows.Close()

	var items []domain.Location
	for rows.Next() {
		var l domain.Location
		if err := rows.Scan(&l.ID, &l.Name, &l.Description); err != nil {
			return nil, fmt.Errorf("scan location: %w", err)
		}
		items = append(items, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate equipment: %w", err)
	}
	return items, nil
}
