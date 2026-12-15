package domain

type Role string

const (
	RoleUser     Role = "user"     // student / teacher: reports problems
	RoleEngineer Role = "engineer" // repair lab engineer: works tickets, manages equipment
)

func (r Role) Valid() bool { return r == RoleUser || r == RoleEngineer }

func (r Role) CanManageTickets() bool {
	return r == RoleEngineer
}

func (r Role) CanManageEquipment() bool {
	return r == RoleEngineer
}
