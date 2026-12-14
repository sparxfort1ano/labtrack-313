package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

// insertEvent appends a row to the equipment lifecycle journal inside tx.
func insertEvent(
	ctx context.Context, tx pgx.Tx,
	equipmentID, ticketID int, kind domain.EventKind, comment string,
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

// mapCreateError turns Postgres constraint violations into domain errors.
func mapCreateError(t domain.Ticket, err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return fmt.Errorf("insert ticket: %w", err)
	}

	switch {
	case pgErr.Code == "23505" && pgErr.ConstraintName == "uq_tickets_one_open_per_equipment":
		return fmt.Errorf("equipment %d already has an open ticket: %w", t.EquipmentID, errs.ErrConflict)
	case pgErr.Code == "23503" && pgErr.ConstraintName == "tickets_equipment_id_fkey":
		return fmt.Errorf("equipment %d: %w", t.EquipmentID, errs.ErrNotFound)
	case pgErr.Code == "23503" && pgErr.ConstraintName == "tickets_kind_id_fkey":
		return fmt.Errorf("ticket kind %d: %w", t.Kind.ID, errs.ErrInvalidArgument)
	}

	return fmt.Errorf("insert ticket: %w", err)
}
