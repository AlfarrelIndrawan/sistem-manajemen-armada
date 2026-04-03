package repository

import (
	"time"
	"vehicle-system/shared/models"

	"gorm.io/gorm"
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

func (r *VehicleRepository) GetLastLocation(vehicleID string) (*models.VehicleLocation, error) {
	var data models.VehicleLocation

	err := r.db.
		Where("vehicle_id = ?", vehicleID).
		Order("created_at DESC").
		First(&data).Error

	if err != nil {
		return nil, err
	}

	return &data, nil
}

func (r *VehicleRepository) GetHistory(vehicleID string, start, end *int64) ([]models.VehicleLocation, error) {
	var data []models.VehicleLocation

	query := r.db.Where("vehicle_id = ?", vehicleID)

	if start != nil {
		startTime := time.Unix(*start, 0)
		query = query.Where("created_at >= ?", startTime)
	}

	if end != nil {
		endTime := time.Unix(*end, 0)
		query = query.Where("created_at <= ?", endTime)
	}

	err := query.
		Order("created_at ASC").
		Find(&data).Error

	return data, err
}
