package domain

import "time"

type EventKind string

const (
	EventCommissioned    EventKind = "commissioned"
	EventSoftwareChanged EventKind = "software_changed"
	EventFailureReported EventKind = "failure_reported"
	EventRepairStarted   EventKind = "repair_started"
	EventRepairFinished  EventKind = "repair_finished"
	EventDecommissioned  EventKind = "decommissioned"
)

type Event struct {
	ID        int
	TicketID  *int
	Kind      EventKind
	Comment   string
	CreatedAt time.Time
}
