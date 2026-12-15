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

// UpdateConfig sets the OS and software list and journals the difference.
// The row is locked with FOR UPDATE, so the diff is computed against the
// actual current value even if two people edit at the same moment.
func (r *EquipmentRepository) UpdateConfig(ctx context.Context, id int, os string, software []string) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	return postgres.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		var (
			oldOS, status string
			oldSW         []string
		)

		querySelect := `SELECT os, software, status FROM equipment WHERE id = $1 FOR UPDATE;`
		err := tx.QueryRow(ctx, querySelect, id).Scan(&oldOS, &oldSW, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("equipment %d: %w", id, errs.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("select equipment: %w", err)
		}
		if domain.EquipmentStatus(status) == domain.StatusDecommissioned {
			return fmt.Errorf("equipment %d is decommissioned: %w", id, errs.ErrConflict)
		}

		comment := domain.DescribeConfigChange(oldOS, oldSW, os, software)
		if comment == "" {
			return nil // nothing changed: no update, no journal noise
		}

		queryUpdate := `UPDATE equipment SET os = $2, software = $3 WHERE id = $1;`
		if _, err := tx.Exec(ctx, queryUpdate, id, os, software); err != nil {
			return fmt.Errorf("update equipment: %w", err)
		}

		return postgres.InsertEvent(ctx, tx, id, nil, domain.EventSoftwareChanged, comment)
	})
}
