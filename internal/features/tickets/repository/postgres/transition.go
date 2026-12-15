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

// Transition moves a ticket from -> to, updates the equipment status and
// writes the journal event atomically.
// If someone changed the ticket meanwhile, nothing is updated.
func (r *TicketsRepository) Transition(
	ctx context.Context,
	id int,
	from, to domain.TicketStatus,
	resolution *string,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	effect, ok := to.Effect()
	if !ok {
		return fmt.Errorf("no effect for status %q", to)
	}

	return postgres.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		var equipmentID int
		queryTickets := `
		UPDATE tickets
		SET status     = $3::text,
			resolution = $4::text,
			closed_at  = CASE WHEN $3::text = 'closed' THEN now() END
		WHERE id = $1 AND status = $2
		RETURNING equipment_id;`

		err := tx.QueryRow(ctx, queryTickets,
			id, string(from), string(to), resolution,
		).Scan(&equipmentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ticket %d is no longer %s: %w", id, from, errs.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("update ticket: %w", err)
		}

		queryEquipment := `UPDATE equipment SET status = $2 WHERE id = $1;`
		if _, err := tx.Exec(ctx,
			queryEquipment,
			equipmentID, string(effect.EquipmentStatus),
		); err != nil {
			return fmt.Errorf("update equipment status: %w", err)
		}

		comment := ""
		if resolution != nil {
			comment = *resolution
		}

		return postgres.InsertEvent(ctx, tx, equipmentID, &id, effect.Event, comment)
	})
}
