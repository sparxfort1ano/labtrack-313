package postgres

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
)

type DashboardRepository struct {
	pool postgres.Pool
}

func NewDashboardRepository(pool postgres.Pool) *DashboardRepository {
	return &DashboardRepository{pool: pool}
}

func (r *DashboardRepository) Get(ctx context.Context) (domain.Dashboard, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var d domain.Dashboard

	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.name,
		       count(e.id),
		       count(e.id) FILTER (WHERE e.status = 'operational'),
		       count(e.id) FILTER (WHERE e.status = 'needs_service'),
		       count(e.id) FILTER (WHERE e.status = 'in_repair'),
		       count(e.id) FILTER (WHERE e.status = 'decommissioned')
		FROM locations l
		LEFT JOIN equipment e ON e.location_id = l.id
		GROUP BY l.id, l.name
		ORDER BY l.id;`)
	if err != nil {
		return domain.Dashboard{}, fmt.Errorf("select location stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var s domain.LocationStats
		if err := rows.Scan(&s.ID, &s.Name, &s.Total,
			&s.Operational, &s.NeedsService, &s.InRepair, &s.Decommissioned); err != nil {
			return domain.Dashboard{}, fmt.Errorf("scan location stats: %w", err)
		}
		d.Locations = append(d.Locations, s)
		d.Total += s.Total
		d.Operational += s.Operational
		d.NeedsService += s.NeedsService
		d.InRepair += s.InRepair
		d.Decommissioned += s.Decommissioned
	}
	if err := rows.Err(); err != nil {
		return domain.Dashboard{}, fmt.Errorf("iterate location stats: %w", err)
	}
	rows.Close()

	err = r.pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE status = 'new'),
		       count(*) FILTER (WHERE status = 'in_progress'),
		       count(*) FILTER (WHERE status = 'closed')
		FROM tickets;`,
	).Scan(&d.TicketsNew, &d.TicketsInProgress, &d.TicketsClosed)
	if err != nil {
		return domain.Dashboard{}, fmt.Errorf("select ticket stats: %w", err)
	}
	return d, nil
}
