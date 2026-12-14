package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

// Events returns the device lifecycle journal, newest first.
func (r *EquipmentRepository) Events(ctx context.Context, equipmentID int) ([]domain.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, ticket_id, kind, comment, created_at
	FROM equipment_events
	WHERE equipment_id = $1
	ORDER BY created_at DESC, id DESC;`

	rows, err := r.pool.Query(ctx, query, equipmentID)
	if err != nil {
		return nil, fmt.Errorf("select events: %w", err)
	}
	defer rows.Close()

	var items []domain.Event
	for rows.Next() {
		var (
			e    domain.Event
			kind string
		)

		if err := rows.Scan(&e.ID, &e.TicketID, &kind, &e.Comment, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}

		e.Kind = domain.EventKind(kind)
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}

	return items, nil
}
