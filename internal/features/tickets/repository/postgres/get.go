package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

const ticketSelect = `
	SELECT t.id, t.equipment_id, k.id, k.name, t.description,
	       t.priority, t.status, t.resolution, t.created_at, t.closed_at
	FROM tickets t
	JOIN ticket_kinds k ON k.id = t.kind_id`

// scanner is satisfied by both pgx.Row and pgx.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func scanTicket(s scanner) (domain.Ticket, error) {
	var (
		t                domain.Ticket
		priority, status string
	)

	if err := s.Scan(&t.ID, &t.EquipmentID, &t.Kind.ID, &t.Kind.Name, &t.Description,
		&priority, &status, &t.Resolution, &t.CreatedAt, &t.ClosedAt); err != nil {
		return domain.Ticket{}, err
	}

	t.Priority, t.Status = domain.TicketPriority(priority), domain.TicketStatus(status)
	return t, nil
}

func (r *TicketsRepository) Get(ctx context.Context, id int) (domain.Ticket, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := ticketSelect + ` WHERE t.id = $1;`

	t, err := scanTicket(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Ticket{}, fmt.Errorf("ticket %d: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("scan ticket: %w", err)
	}

	return t, nil
}

// ListByEquipment returns all tickets of a device, newest first.
func (r *TicketsRepository) ListByEquipment(ctx context.Context, equipmentID int) ([]domain.Ticket, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := ticketSelect + ` WHERE t.equipment_id = $1 ORDER BY t.created_at DESC, t.id DESC;`

	rows, err := r.pool.Query(ctx, query, equipmentID)
	if err != nil {
		return nil, fmt.Errorf("select tickets: %w", err)
	}
	defer rows.Close()

	var items []domain.Ticket
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, fmt.Errorf("scan ticket: %w", err)
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tickets: %w", err)
	}

	return items, nil
}
