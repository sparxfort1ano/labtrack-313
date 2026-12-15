package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

func (r *TicketsRepository) List(ctx context.Context, f domain.TicketFilter) ([]domain.TicketListItem, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var status *string
	if f.Status != nil {
		s := string(*f.Status)
		status = &s
	}

	rows, err := r.pool.Query(ctx, `
		SELECT t.id, t.equipment_id, k.id, k.name, t.description,
		       t.priority, t.status, t.resolution, t.created_at, t.closed_at,
		       e.inventory_number, e.name
		FROM tickets t
		JOIN ticket_kinds k ON k.id = t.kind_id
		JOIN equipment e    ON e.id = t.equipment_id
		WHERE ($1::text IS NULL OR t.status = $1)
		ORDER BY t.created_at DESC, t.id DESC;`, status)
	if err != nil {
		return nil, fmt.Errorf("select tickets: %w", err)
	}
	defer rows.Close()

	var items []domain.TicketListItem
	for rows.Next() {
		var (
			it               domain.TicketListItem
			priority, status string
		)
		if err := rows.Scan(&it.ID, &it.EquipmentID, &it.Kind.ID, &it.Kind.Name, &it.Description,
			&priority, &status, &it.Resolution, &it.CreatedAt, &it.ClosedAt,
			&it.InventoryNumber, &it.EquipmentName); err != nil {
			return nil, fmt.Errorf("scan ticket: %w", err)
		}
		it.Priority = domain.TicketPriority(priority)
		it.Status = domain.TicketStatus(status)
		items = append(items, it)
	}
	return items, rows.Err()
}
