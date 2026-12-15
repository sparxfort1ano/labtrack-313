package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

// Create inserts a device and its 'commissioned' journal event in one transaction.
func (r *EquipmentRepository) Create(ctx context.Context, e domain.Equipment) (domain.Equipment, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	err := postgres.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO equipment (inventory_number, name, location_id, os, software)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, created_at;`,
			e.InventoryNumber, e.Name, e.Location.ID, e.OS, e.Software,
		).Scan(&e.ID, &e.CreatedAt)
		switch {
		case postgres.IsUniqueViolation(err, "equipment"):
			return fmt.Errorf("inventory number %q: %w", e.InventoryNumber, errs.ErrAlreadyExists)
		case postgres.IsForeignKeyViolation(err, "equipment"):
			return fmt.Errorf("location %d: %w", e.Location.ID, errs.ErrInvalidArgument)
		case err != nil:
			return fmt.Errorf("insert equipment: %w", err)
		}
		return postgres.InsertEvent(ctx, tx, e.ID, nil, domain.EventCommissioned, "Ввод в эксплуатацию")
	})
	if err != nil {
		return domain.Equipment{}, err
	}
	e.Status = domain.StatusOperational
	return e, nil
}
