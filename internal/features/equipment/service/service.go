package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

type EquipmentRepository interface {
	List(ctx context.Context, f domain.EquipmentFilter) ([]domain.Equipment, error)
	Get(ctx context.Context, id int) (domain.Equipment, error)
	Events(ctx context.Context, equipmentID int) ([]domain.Event, error)
	Decommission(ctx context.Context, id int, reason string) error
	UpdateConfig(ctx context.Context, id int, os string, software []string) error
	Create(ctx context.Context, e domain.Equipment) (domain.Equipment, error)
	RandomOperationalID(ctx context.Context) (int, error)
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

func (s *EquipmentService) Events(ctx context.Context, equipmentID int) ([]domain.Event, error) {
	items, err := s.repo.Events(ctx, equipmentID)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	return items, nil
}

const (
	maxReasonLen    = 500
	maxOSLen        = 100
	maxSoftwareLen  = 100
	maxSoftwareCnt  = 50
	maxInventoryLen = 50
	maxNameLen      = 200
)

func (s *EquipmentService) Decommission(ctx context.Context, id int, reason string) error {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n == 0 || n > maxReasonLen {
		return fmt.Errorf("reason length %d: %w", n, errs.ErrInvalidArgument)
	}
	if err := s.repo.Decommission(ctx, id, reason); err != nil {
		return fmt.Errorf("decommission equipment: %w", err)
	}
	return nil
}

func (s *EquipmentService) Create(ctx context.Context, e domain.Equipment) (domain.Equipment, error) {
	e.InventoryNumber = strings.TrimSpace(e.InventoryNumber)
	e.Name = strings.TrimSpace(e.Name)
	e.OS = strings.TrimSpace(e.OS)

	if n := utf8.RuneCountInString(e.InventoryNumber); n == 0 || n > maxInventoryLen {
		return domain.Equipment{}, fmt.Errorf("inventory number length %d: %w", n, errs.ErrInvalidArgument)
	}
	if n := utf8.RuneCountInString(e.Name); n == 0 || n > maxNameLen {
		return domain.Equipment{}, fmt.Errorf("name length %d: %w", n, errs.ErrInvalidArgument)
	}
	if e.Location.ID <= 0 {
		return domain.Equipment{}, fmt.Errorf("location id: %w", errs.ErrInvalidArgument)
	}
	if err := validateConfig(e.OS, e.Software); err != nil {
		return domain.Equipment{}, err
	}
	if e.Software == nil {
		e.Software = []string{}
	}

	created, err := s.repo.Create(ctx, e)
	if err != nil {
		return domain.Equipment{}, fmt.Errorf("create equipment: %w", err)
	}
	return created, nil
}

func (s *EquipmentService) UpdateConfig(ctx context.Context, id int, os string, software []string) error {
	os = strings.TrimSpace(os)
	if err := validateConfig(os, software); err != nil {
		return err
	}
	if software == nil {
		software = []string{}
	}
	if err := s.repo.UpdateConfig(ctx, id, os, software); err != nil {
		return fmt.Errorf("update equipment config: %w", err)
	}
	return nil
}

func validateConfig(os string, software []string) error {
	if utf8.RuneCountInString(os) > maxOSLen {
		return fmt.Errorf("os too long: %w", errs.ErrInvalidArgument)
	}
	if len(software) > maxSoftwareCnt {
		return fmt.Errorf("too many software items: %w", errs.ErrInvalidArgument)
	}
	for _, item := range software {
		if utf8.RuneCountInString(item) > maxSoftwareLen {
			return fmt.Errorf("software item too long: %w", errs.ErrInvalidArgument)
		}
	}
	return nil
}

func (s *EquipmentService) RandomOperationalID(ctx context.Context) (int, error) {
	id, err := s.repo.RandomOperationalID(ctx)
	if err != nil {
		return 0, fmt.Errorf("pick random equipment: %w", err)
	}
	return id, nil
}
