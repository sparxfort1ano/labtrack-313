package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

// Create inserts the ticket, moves the equipment to needs_service and
// writes a journal event. All three steps are one transaction.
func (r *TicketsRepository) Create(ctx context.Context, t domain.Ticket) (domain.Ticket, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	effect, ok := domain.TicketNew.Effect()
	if !ok {
		return domain.Ticket{}, fmt.Errorf("no effect for status %q", domain.TicketNew)
	}

	err := postgres.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		queryTickets := `
		INSERT INTO tickets (equipment_id, kind_id, description, priority)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at;`

		err := tx.QueryRow(ctx, queryTickets, t.EquipmentID, t.Kind.ID, t.Description, string(t.Priority)).Scan(&t.ID, &status, &t.CreatedAt)
		if err != nil {
			return mapCreateError(t, err)
		}
		t.Status = domain.TicketStatus(status)

		queryEquipment := `
		UPDATE equipment SET status = $2
		WHERE id = $1 AND status <> 'decommissioned';`

		tag, err := tx.Exec(ctx, queryEquipment, t.EquipmentID, string(effect.EquipmentStatus))
		if err != nil {
			return fmt.Errorf("update equipment status: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("equipment %d is decommissioned: %w", t.EquipmentID, errs.ErrConflict)
		}

		return postgres.InsertEvent(ctx, tx, t.EquipmentID, &t.ID, effect.Event, t.Description)
	})
	if err != nil {
		return domain.Ticket{}, err
	}

	return t, nil
}
