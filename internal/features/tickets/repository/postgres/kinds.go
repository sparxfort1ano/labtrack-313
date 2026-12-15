package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

func (r *TicketsRepository) Kinds(ctx context.Context) ([]domain.TicketKind, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `SELECT id, name FROM ticket_kinds ORDER BY id;`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("select ticket kinds: %w", err)
	}
	defer rows.Close()

	var items []domain.TicketKind
	for rows.Next() {
		var k domain.TicketKind
		if err := rows.Scan(&k.ID, &k.Name); err != nil {
			return nil, fmt.Errorf("scan ticket kind: %w", err)
		}
		items = append(items, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ticket kinds: %w", err)
	}

	return items, rows.Err()
}

func (r *TicketsRepository) CreateKind(ctx context.Context, name string) (domain.TicketKind, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `INSERT INTO ticket_kinds (name) VALUES ($1) RETURNING id, name;`

	var k domain.TicketKind
	err := r.pool.QueryRow(ctx, query, name).Scan(&k.ID, &k.Name)
	if postgres.IsUniqueViolation(err, "ticket_kinds") {
		return domain.TicketKind{}, fmt.Errorf("ticket kind %q: %w", name, errs.ErrAlreadyExists)
	}
	if err != nil {
		return domain.TicketKind{}, fmt.Errorf("insert ticket kind: %w", err)
	}
	return k, nil
}
