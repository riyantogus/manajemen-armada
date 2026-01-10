package repositories

import (
	"manajemen-armada/internal/models"

	"gorm.io/gorm"
)

type ILocationRepository interface {
	SaveLocation(location *models.VehicleLocation) error
	GetLastLocation(vehicleID string) (*models.VehicleLocation, error)
	GetLocationHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error)
}

type locationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) ILocationRepository {
	return &locationRepository{db: db}
}

func (r *locationRepository) SaveLocation(location *models.VehicleLocation) error {
	return r.db.Create(location).Error
}

func (r *locationRepository) GetLastLocation(vehicleID string) (*models.VehicleLocation, error) {
	var location models.VehicleLocation
	err := r.db.
		Where("vehicle_id = ?", vehicleID).
		Order("timestamp DESC").
		First(&location).Error

	return &location, err
}

func (r *locationRepository) GetLocationHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error) {
	var locations []models.VehicleLocation
	err := r.db.
		Where("vehicle_id = ? AND timestamp BETWEEN ? AND ?", vehicleID, start, end).
		Order("timestamp asc").
		Find(&locations).Error
	return locations, err
}
