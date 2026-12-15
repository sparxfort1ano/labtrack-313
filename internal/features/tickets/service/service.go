package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

type TicketsRepository interface {
	Create(ctx context.Context, t domain.Ticket) (domain.Ticket, error)
	Get(ctx context.Context, id int) (domain.Ticket, error)
	Transition(ctx context.Context, id int, from, to domain.TicketStatus, resolution *string) error
	Kinds(ctx context.Context) ([]domain.TicketKind, error)
	ListByEquipment(ctx context.Context, equipmentID int) ([]domain.Ticket, error)
	CreateKind(ctx context.Context, name string) (domain.TicketKind, error)
	List(ctx context.Context, f domain.TicketFilter) ([]domain.TicketListItem, error)
}

type TicketsService struct {
	repo TicketsRepository
}

func NewTicketsService(repo TicketsRepository) *TicketsService {
	return &TicketsService{repo: repo}
}

func (s *TicketsService) Create(ctx context.Context, t domain.Ticket) (domain.Ticket, error) {
	if t.Priority == "" {
		t.Priority = domain.PriorityMedium
	}
	t.Description = strings.TrimSpace(t.Description)
	if err := t.Validate(); err != nil {
		return domain.Ticket{}, fmt.Errorf("validate ticket: %w", err)
	}
	created, err := s.repo.Create(ctx, t)
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("create ticket: %w", err)
	}
	return created, nil
}

func (s *TicketsService) Start(ctx context.Context, id int) error {
	// Start: new -> in_progress.
	return s.move(ctx, id, domain.TicketInProgress, nil)
}

func (s *TicketsService) Close(ctx context.Context, id int, resolution string) error {
	// Close: in_progress -> closed. A resolution is mandatory.
	resolution = strings.TrimSpace(resolution)
	if resolution == "" {
		return fmt.Errorf("resolution is empty: %w", errs.ErrInvalidArgument)
	}
	return s.move(ctx, id, domain.TicketClosed, &resolution)
}

func (s *TicketsService) move(ctx context.Context, id int, to domain.TicketStatus, resolution *string) error {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("get ticket: %w", err)
	}
	if !t.Status.CanMoveTo(to) {
		return fmt.Errorf("ticket %d: %s -> %s not allowed: %w", id, t.Status, to, errs.ErrConflict)
	}
	if err := s.repo.Transition(ctx, id, t.Status, to, resolution); err != nil {
		return fmt.Errorf("move ticket: %w", err)
	}
	return nil
}

func (s *TicketsService) Kinds(ctx context.Context) ([]domain.TicketKind, error) {
	kinds, err := s.repo.Kinds(ctx)
	if err != nil {
		return nil, fmt.Errorf("list ticket kinds: %w", err)
	}
	return kinds, nil
}

func (s *TicketsService) Get(ctx context.Context, id int) (domain.Ticket, error) {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("get ticket: %w", err)
	}
	return t, nil
}

func (s *TicketsService) ListByEquipment(ctx context.Context, equipmentID int) ([]domain.Ticket, error) {
	items, err := s.repo.ListByEquipment(ctx, equipmentID)
	if err != nil {
		return nil, fmt.Errorf("list tickets: %w", err)
	}

	return items, nil
}

func (s *TicketsService) CreateKind(ctx context.Context, name string) (domain.TicketKind, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n == 0 || n > 50 {
		return domain.TicketKind{}, fmt.Errorf("kind name length %d: %w", n, errs.ErrInvalidArgument)
	}

	k, err := s.repo.CreateKind(ctx, name)
	if err != nil {
		return domain.TicketKind{}, fmt.Errorf("create ticket kind: %w", err)
	}

	return k, nil
}

func (s *TicketsService) List(ctx context.Context, f domain.TicketFilter) ([]domain.TicketListItem, error) {
	if f.Status != nil && !f.Status.Valid() {
		return nil, fmt.Errorf("status %q: %w", *f.Status, errs.ErrInvalidArgument)
	}
	items, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list tickets: %w", err)
	}
	return items, nil
}
