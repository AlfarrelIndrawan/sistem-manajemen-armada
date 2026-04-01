package repository

import (
	"gorm.io/gorm"
	"vehicle-system/shared/models"
)

type VehicleRepository struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) *VehicleRepository {
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) GetAll() ([]models.VehicleLocation, error) {
	var vehicles []models.VehicleLocation
	err := r.db.Find(&vehicles).Error
	return vehicles, err
}