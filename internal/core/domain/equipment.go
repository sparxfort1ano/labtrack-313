package domain

import (
	"fmt"
	"strings"
	"time"
)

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

// ParseSoftware splits user input by commas and new lines, trims items
// and drops empty ones and duplicates. The result is never nil:
// pgx writes a nil slice as NULL, and the column is NOT NULL.
func ParseSoftware(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	})
	seen := make(map[string]struct{}, len(fields))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if _, dup := seen[f]; dup {
			continue
		}
		seen[f] = struct{}{}
		out = append(out, f)
	}
	return out
}

// DescribeConfigChange builds the journal comment. Empty string means "nothing changed".
func DescribeConfigChange(oldOS string, oldSW []string, newOS string, newSW []string) string {
	var parts []string
	if oldOS != newOS {
		parts = append(parts, fmt.Sprintf("ОС: %s -> %s", dash(oldOS), dash(newOS)))
	}
	added, removed := diff(oldSW, newSW)
	if len(added) > 0 {
		parts = append(parts, "Установлено: "+strings.Join(added, ", "))
	}
	if len(removed) > 0 {
		parts = append(parts, "Удалено: "+strings.Join(removed, ", "))
	}
	return strings.Join(parts, "; ")
}

func diff(oldList, newList []string) (added, removed []string) {
	oldSet, newSet := toSet(oldList), toSet(newList)
	for _, s := range newList {
		if _, ok := oldSet[s]; !ok {
			added = append(added, s)
		}
	}
	for _, s := range oldList {
		if _, ok := newSet[s]; !ok {
			removed = append(removed, s)
		}
	}
	return added, removed
}

func toSet(list []string) map[string]struct{} {
	m := make(map[string]struct{}, len(list))
	for _, s := range list {
		m[s] = struct{}{}
	}
	return m
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
