package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

func (r *EquipmentRepository) Get(ctx context.Context, id int) (domain.Equipment, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT e.id, e.inventory_number, e.name, l.id, l.name,
	       e.os, e.software, e.status, e.created_at
	FROM equipment e
	JOIN locations l ON l.id = e.location_id
	WHERE e.id = $1;`

	var (
		e      domain.Equipment
		status string
	)
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&e.ID, &e.InventoryNumber, &e.Name, &e.Location.ID, &e.Location.Name,
		&e.OS, &e.Software, &status, &e.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Equipment{}, fmt.Errorf("equipment %d: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return domain.Equipment{}, fmt.Errorf("scan equipment: %w", err)
	}
	e.Status = domain.EquipmentStatus(status)
	return e, nil
}
