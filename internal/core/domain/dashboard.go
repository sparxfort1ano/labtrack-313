package domain

type LocationStats struct {
	Location
	Total, Operational, NeedsService, InRepair, Decommissioned int
}

type Dashboard struct {
	Total, Operational, NeedsService, InRepair, Decommissioned int
	TicketsNew, TicketsInProgress, TicketsClosed               int
	Locations                                                  []LocationStats
}
