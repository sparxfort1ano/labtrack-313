package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

func (r *EquipmentRepository) List(
	ctx context.Context,
	f domain.EquipmentFilter,
) ([]domain.Equipment, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var status *string
	if f.Status != nil {
		s := string(*f.Status)
		status = &s
	}

	query := `
	SELECT e.id, e.inventory_number, e.name, l.id, l.name,
	       e.os, e.software, e.status, e.created_at
	FROM equipment e
	JOIN locations l ON l.id = e.location_id
	WHERE ($1::int  IS NULL OR e.location_id = $1)
	  AND ($2::text IS NULL OR e.status      = $2)
	ORDER BY e.inventory_number;`

	rows, err := r.pool.Query(ctx, query, f.LocationID, status)
	if err != nil {
		return nil, fmt.Errorf("select equipment: %w", err)
	}
	defer rows.Close()

	var items []domain.Equipment
	for rows.Next() {
		var (
			e      domain.Equipment
			status string
		)
		if err := rows.Scan(
			&e.ID, &e.InventoryNumber, &e.Name, &e.Location.ID, &e.Location.Name,
			&e.OS, &e.Software, &status, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan equipment: %w", err)
		}
		e.Status = domain.EquipmentStatus(status)
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate equipment: %w", err)
	}
	return items, nil
}
