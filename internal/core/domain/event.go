package domain

type EventKind string

const (
	EventCommissioned    EventKind = "commissioned"
	EventSoftwareChanged EventKind = "software_changed"
	EventFailureReported EventKind = "failure_reported"
	EventRepairStarted   EventKind = "repair_started"
	EventRepairFinished  EventKind = "repair_finished"
	EventDecommissioned  EventKind = "decommissioned"
)
