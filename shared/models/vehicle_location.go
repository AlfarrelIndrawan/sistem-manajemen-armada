package models

import "time"

type VehicleLocation struct {
	ID        uint      `gorm:"primaryKey"`
	VehicleID string    `gorm:"column:vehicle_id"`
	Latitude  float64   `gorm:"column:latitude"`
	Longitude float64   `gorm:"column:longitude"`
	CreatedAt time.Time `gorm:"column:created_at"`
}
