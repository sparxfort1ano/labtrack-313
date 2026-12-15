package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

func (r *LocationsRepository) Create(ctx context.Context, l domain.Location) (domain.Location, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	err := r.pool.QueryRow(ctx,
		`INSERT INTO locations (name, description) VALUES ($1, $2) RETURNING id;`,
		l.Name, l.Description,
	).Scan(&l.ID)
	if postgres.IsUniqueViolation(err, "locations") {
		return domain.Location{}, fmt.Errorf("location %q: %w", l.Name, errs.ErrAlreadyExists)
	}
	if err != nil {
		return domain.Location{}, fmt.Errorf("insert location: %w", err)
	}
	return l, nil
}

func (r *LocationsRepository) Update(ctx context.Context, l domain.Location) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tag, err := r.pool.Exec(ctx,
		`UPDATE locations SET name = $2, description = $3 WHERE id = $1;`,
		l.ID, l.Name, l.Description,
	)
	if postgres.IsUniqueViolation(err, "locations") {
		return fmt.Errorf("location %q: %w", l.Name, errs.ErrAlreadyExists)
	}
	if err != nil {
		return fmt.Errorf("update location: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("location %d: %w", l.ID, errs.ErrNotFound)
	}
	return nil
}
