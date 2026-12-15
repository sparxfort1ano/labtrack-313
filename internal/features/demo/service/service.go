package service

import (
	"context"
	"fmt"
	"math/rand/v2"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
)

type EquipmentPicker interface {
	RandomOperationalID(ctx context.Context) (int, error)
}

type TicketsCreator interface {
	Create(ctx context.Context, t domain.Ticket) (domain.Ticket, error)
	Kinds(ctx context.Context) ([]domain.TicketKind, error)
}

type DemoService struct {
	equipment EquipmentPicker
	tickets   TicketsCreator
	reset     func(ctx context.Context) error
}

// reset is injected (in main it wraps seed.Reset), so the service doesn't know about the pool.
func NewDemoService(e EquipmentPicker, t TicketsCreator, reset func(ctx context.Context) error) *DemoService {
	return &DemoService{equipment: e, tickets: t, reset: reset}
}

// Failure descriptions by ticket kind name; other kinds use the fallback.
var failures = map[string][]string{
	"Аппаратная":  {"Не включается монитор", "Перегрев и самопроизвольное выключение", "Не работает клавиатура", "Шум и сбои жёсткого диска"},
	"Программная": {"Не запускается Docker", "Зависает после обновления ОС", "Не открывается Компас-3D", "Ошибка лицензии ПО"},
	"Сетевая":     {"Нет доступа к серверу", "Не подключается к сети", "Пропадает соединение", "Не открываются внутренние сайты"},
}

const fallbackFailure = "Неисправность, требуется диагностика"

var priorities = []domain.TicketPriority{domain.PriorityLow, domain.PriorityMedium, domain.PriorityHigh}

// SimulateFailure creates a ticket for a random operational device,
// exactly as a user would do it through the form.
func (s *DemoService) SimulateFailure(ctx context.Context) (domain.Ticket, error) {
	equipmentID, err := s.equipment.RandomOperationalID(ctx)
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("simulate failure: %w", err)
	}
	kinds, err := s.tickets.Kinds(ctx)
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("simulate failure: %w", err)
	}
	if len(kinds) == 0 {
		return domain.Ticket{}, fmt.Errorf("simulate failure: no ticket kinds")
	}

	kind := kinds[rand.IntN(len(kinds))]
	description := fallbackFailure
	if list := failures[kind.Name]; len(list) > 0 {
		description = list[rand.IntN(len(list))]
	}

	t, err := s.tickets.Create(ctx, domain.Ticket{
		EquipmentID: equipmentID,
		Kind:        kind,
		Description: description,
		Priority:    priorities[rand.IntN(len(priorities))],
	})
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("simulate failure: %w", err)
	}
	return t, nil
}

func (s *DemoService) Reset(ctx context.Context) error {
	if err := s.reset(ctx); err != nil {
		return fmt.Errorf("reset demo data: %w", err)
	}
	return nil
}
