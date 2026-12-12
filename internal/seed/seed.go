package seed

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

//go:embed seed.sql
var seedSQL string

// Seed fills an empty database with demo data. It does nothing if data already exists.
// Returns true if the data was inserted.
func Seed(ctx context.Context, pool postgres.Pool) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var empty bool
	if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM locations)`).Scan(&empty); err != nil {
		return false, fmt.Errorf("check empty db: %w", err)
	}
	if !empty {
		return false, nil
	}

	if _, err := tx.Exec(ctx, seedSQL); err != nil {
		return false, fmt.Errorf("exec seed: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit: %w", err)
	}
	return true, nil
}

// Reset wipes all data and inserts the demo data again (for the "reset demo" button).
func Reset(ctx context.Context, pool postgres.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `TRUNCATE equipment_events, tickets, equipment, ticket_kinds, locations RESTART IDENTITY`); err != nil {
		return fmt.Errorf("truncate: %w", err)
	}
	if _, err := tx.Exec(ctx, seedSQL); err != nil {
		return fmt.Errorf("exec seed: %w", err)
	}
	return tx.Commit(ctx)
}
