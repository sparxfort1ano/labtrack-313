package service

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

type DashboardRepository interface {
	Get(ctx context.Context) (domain.Dashboard, error)
}

type DashboardService struct {
	repo DashboardRepository
}

func NewDashboardService(repo DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) Get(ctx context.Context) (domain.Dashboard, error) {
	d, err := s.repo.Get(ctx)
	if err != nil {
		return domain.Dashboard{}, fmt.Errorf("get dashboard: %w", err)
	}
	return d, nil
}
