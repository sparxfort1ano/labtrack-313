package service

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

type LocationsRepository interface {
	List(ctx context.Context) ([]domain.Location, error)
}

type LocationsService struct {
	repo LocationsRepository
}

func NewLocationsService(repo LocationsRepository) *LocationsService {
	return &LocationsService{repo: repo}
}

func (s *LocationsService) List(ctx context.Context) ([]domain.Location, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list locations: %w", err)
	}
	return items, nil
}
