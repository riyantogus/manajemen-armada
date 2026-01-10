package models

import "time"

type VehicleLocation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VehicleID string    `gorm:"type:varchar(50);not null;index:idx_vehicle_id" json:"vehicle_id"`
	Latitude  float64   `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude float64   `gorm:"type:decimal(11,8);not null" json:"longitude"`
	Timestamp int64     `gorm:"not null;index:idx_timestamp" json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
}

func (VehicleLocation) TableName() string {
	return "vehicle_loctions"
}
