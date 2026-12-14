package service

import (
	"context"
	"fmt"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

type EquipmentRepository interface {
	List(ctx context.Context, f domain.EquipmentFilter) ([]domain.Equipment, error)
	Get(ctx context.Context, id int) (domain.Equipment, error)
}

type EquipmentService struct {
	repo EquipmentRepository
}

func NewEquipmentService(repo EquipmentRepository) *EquipmentService {
	return &EquipmentService{repo: repo}
}

func (s *EquipmentService) List(ctx context.Context, f domain.EquipmentFilter) ([]domain.Equipment, error) {
	if f.Status != nil && !f.Status.Valid() {
		return nil, fmt.Errorf("status %q: %w", *f.Status, errs.ErrInvalidArgument)
	}
	items, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list equipment: %w", err)
	}
	return items, nil
}

func (s *EquipmentService) Get(ctx context.Context, id int) (domain.Equipment, error) {
	e, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Equipment{}, fmt.Errorf("get equipment: %w", err)
	}
	return e, nil
}
