package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

// Decommission moves an operational device to decommissioned and journals it.
func (r *EquipmentRepository) Decommission(ctx context.Context, id int, reason string) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	return postgres.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		queryUpdate := `
		UPDATE equipment SET status = $2
		WHERE id = $1 AND status = $3;`

		tag, err := tx.Exec(ctx, queryUpdate, id, string(domain.StatusDecommissioned), string(domain.StatusOperational))
		if err != nil {
			return fmt.Errorf("update equipment status: %w", err)
		}

		if tag.RowsAffected() == 0 {
			var status string
			querySelect := `SELECT status FROM equipment WHERE id = $1;`
			err := tx.QueryRow(ctx, querySelect, id).Scan(&status)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("equipment %d: %w", id, errs.ErrNotFound)
			}
			if err != nil {
				return fmt.Errorf("select equipment status: %w", err)
			}
			return fmt.Errorf("equipment %d is %s, only operational can be decommissioned: %w",
				id, status, errs.ErrConflict)
		}

		return postgres.InsertEvent(ctx, tx, id, nil, domain.EventDecommissioned, reason)
	})
}
