package services

import (
	"log"
	"manajemen-armada/internal/dto"
	"manajemen-armada/internal/models"
	"manajemen-armada/internal/repositories"
)

type ILocationService interface {
	SaveLocation(msg dto.VehicleLocation)
	GetLastLocation(vehicleID string) (*models.VehicleLocation, error)
	GetLocationHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error)
}

type locationService struct {
	Repo repositories.ILocationRepository
}

func NewLocationService(repo repositories.ILocationRepository) ILocationService {
	return &locationService{Repo: repo}
}

func (s *locationService) SaveLocation(msg dto.VehicleLocation) {
	location := models.VehicleLocation{
		VehicleID: msg.VehicleID,
		Latitude:  msg.Latitude,
		Longitude: msg.Longitude,
		Timestamp: msg.Timestamp,
	}

	if err := s.Repo.SaveLocation(&location); err != nil {
		log.Println("failed to save location:", err)
	}
}

func (s *locationService) GetLastLocation(vehicleID string) (*models.VehicleLocation, error) {
	return s.Repo.GetLastLocation(vehicleID)
}

func (s *locationService) GetLocationHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error) {
	return s.Repo.GetLocationHistory(vehicleID, start, end)
}
