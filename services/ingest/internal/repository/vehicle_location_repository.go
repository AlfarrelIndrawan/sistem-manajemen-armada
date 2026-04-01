package repository

import (
	"gorm.io/gorm"
	"vehicle-system/shared/models"
)

type VehicleLocationRepository struct {
	db *gorm.DB
}

func NewVehicleLocationRepository(db *gorm.DB) *VehicleLocationRepository {
	return &VehicleLocationRepository{db: db}
}

func (r *VehicleLocationRepository) Insert(data *models.VehicleLocation) error {
	return r.db.Create(data).Error
}