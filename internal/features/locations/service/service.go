package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

type LocationsRepository interface {
	List(ctx context.Context) ([]domain.Location, error)
	Create(ctx context.Context, l domain.Location) (domain.Location, error)
	Update(ctx context.Context, l domain.Location) error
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

func (s *LocationsService) Create(ctx context.Context, l domain.Location) (domain.Location, error) {
	l.Name, l.Description = strings.TrimSpace(l.Name), strings.TrimSpace(l.Description)
	if err := l.Validate(); err != nil {
		return domain.Location{}, fmt.Errorf("validate location: %w", err)
	}
	created, err := s.repo.Create(ctx, l)
	if err != nil {
		return domain.Location{}, fmt.Errorf("create location: %w", err)
	}
	return created, nil
}

func (s *LocationsService) Update(ctx context.Context, l domain.Location) error {
	l.Name, l.Description = strings.TrimSpace(l.Name), strings.TrimSpace(l.Description)
	if err := l.Validate(); err != nil {
		return fmt.Errorf("validate location: %w", err)
	}
	if err := s.repo.Update(ctx, l); err != nil {
		return fmt.Errorf("update location: %w", err)
	}
	return nil
}
