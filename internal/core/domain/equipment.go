package domain

import "time"

type EquipmentStatus string

const (
	StatusOperational    EquipmentStatus = "operational"
	StatusNeedsService   EquipmentStatus = "needs_service"
	StatusInRepair       EquipmentStatus = "in_repair"
	StatusDecommissioned EquipmentStatus = "decommissioned"
)

func (s EquipmentStatus) Valid() bool {
	switch s {
	case StatusOperational, StatusNeedsService, StatusInRepair, StatusDecommissioned:
		return true
	}
	return false
}

type Equipment struct {
	ID              int
	InventoryNumber string
	Name            string
	Location        Location
	OS              string
	Software        []string
	Status          EquipmentStatus
	CreatedAt       time.Time
}

// EquipmentFilter fields are set to nil when it is assumed that there are no filters.
type EquipmentFilter struct {
	LocationID *int
	Status     *EquipmentStatus
}
