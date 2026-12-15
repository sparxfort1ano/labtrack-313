package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

// RandomOperationalID returns the id of a random operational device.
func (r *EquipmentRepository) RandomOperationalID(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var id int
	err := r.pool.QueryRow(ctx,
		`SELECT id FROM equipment WHERE status = 'operational' ORDER BY random() LIMIT 1;`,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("no operational equipment: %w", errs.ErrNotFound)
	}
	if err != nil {
		return 0, fmt.Errorf("select random equipment: %w", err)
	}
	return id, nil
}
