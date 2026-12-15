package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

// InsertEvent appends a row to the equipment lifecycle journal inside tx.
// ticketID is nil for events that don't belong to a ticket.
func InsertEvent(
	ctx context.Context, tx pgx.Tx,
	equipmentID int, ticketID *int, kind domain.EventKind, comment string,
) error {
	query := `
	INSERT INTO equipment_events (equipment_id, ticket_id, kind, comment)
	VALUES ($1, $2, $3, $4);`

	_, err := tx.Exec(ctx, query, equipmentID, ticketID, string(kind), comment)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}

	return nil
}
