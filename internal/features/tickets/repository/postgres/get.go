package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

func (r *TicketsRepository) Get(ctx context.Context, id int) (domain.Ticket, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var (
		t                domain.Ticket
		priority, status string
	)

	query := `
	SELECT t.id, t.equipment_id, k.id, k.name, t.description,
			t.priority, t.status, t.resolution, t.created_at, t.closed_at
	FROM tickets t
	JOIN ticket_kinds k ON k.id = t.kind_id
	WHERE t.id = $1;`

	err := r.pool.QueryRow(ctx, query, id).Scan(&t.ID, &t.EquipmentID, &t.Kind.ID, &t.Kind.Name, &t.Description,
		&priority, &status, &t.Resolution, &t.CreatedAt, &t.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Ticket{}, fmt.Errorf("ticket %d: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("scan ticket: %w", err)
	}

	t.Priority, t.Status = domain.TicketPriority(priority), domain.TicketStatus(status)
	return t, nil
}
