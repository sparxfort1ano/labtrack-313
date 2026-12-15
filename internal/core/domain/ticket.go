package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

type TicketKind struct {
	ID   int
	Name string
}

type TicketPriority string

const (
	PriorityLow    TicketPriority = "low"
	PriorityMedium TicketPriority = "medium"
	PriorityHigh   TicketPriority = "high"
)

func (p TicketPriority) Valid() bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	}
	return false
}

type TicketStatus string

const (
	TicketNew        TicketStatus = "new"
	TicketInProgress TicketStatus = "in_progress"
	TicketClosed     TicketStatus = "closed"
)

var ticketTransitions = map[TicketStatus]TicketStatus{
	TicketNew:        TicketInProgress,
	TicketInProgress: TicketClosed,
}

func (s TicketStatus) CanMoveTo(next TicketStatus) bool {
	to, ok := ticketTransitions[s]
	return ok && to == next
}

// Effect describes what must happen to the equipment and the journal
// when a ticket enters this status.
type Effect struct {
	EquipmentStatus EquipmentStatus
	Event           EventKind
}

var ticketEffects = map[TicketStatus]Effect{
	TicketNew:        {EquipmentStatus: StatusNeedsService, Event: EventFailureReported},
	TicketInProgress: {EquipmentStatus: StatusInRepair, Event: EventRepairStarted},
	TicketClosed:     {EquipmentStatus: StatusOperational, Event: EventRepairFinished},
}

func (s TicketStatus) Effect() (Effect, bool) {
	effect, ok := ticketEffects[s]
	return effect, ok
}

type Ticket struct {
	ID          int
	EquipmentID int
	Kind        TicketKind
	Description string
	Priority    TicketPriority
	Status      TicketStatus
	Resolution  *string
	CreatedAt   time.Time
	ClosedAt    *time.Time
}

const maxDescriptionLen = 1000

// Validate checks a ticket that is about to be created.
func (t Ticket) Validate() error {
	switch {
	case t.EquipmentID <= 0:
		return fmt.Errorf("equipment id: %w", errs.ErrInvalidArgument)
	case t.Kind.ID <= 0:
		return fmt.Errorf("ticket kind: %w", errs.ErrInvalidArgument)
	case !t.Priority.Valid():
		return fmt.Errorf("priority %q: %w", t.Priority, errs.ErrInvalidArgument)
	}
	n := utf8.RuneCountInString(strings.TrimSpace(t.Description))
	if n == 0 || n > maxDescriptionLen {
		return fmt.Errorf("description length %d: %w", n, errs.ErrInvalidArgument)
	}
	return nil
}

type TicketFilter struct {
	Status *TicketStatus // nil = all
}

// TicketListItem is a ticket together with its device, for the common list.
type TicketListItem struct {
	Ticket
	InventoryNumber string
	EquipmentName   string
}

func (s TicketStatus) Valid() bool {
	_, ok := ticketEffects[s]
	return ok
}
