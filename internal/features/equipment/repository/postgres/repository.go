package postgres

import "github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"

type EquipmentRepository struct {
	pool postgres.Pool
}

func NewEquipmentRepository(pool postgres.Pool) *EquipmentRepository {
	return &EquipmentRepository{
		pool: pool,
	}
}
