package mqtt

import (
	"encoding/json"
	"log"

	"manajemen-armada/internal/dto"
	"manajemen-armada/internal/rabbitmq"
	"manajemen-armada/internal/services"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type ISubscriber interface {
	StartSubscriber()
	StopSubscriber()
}

type subscriber struct {
	Client    mqtt.Client
	Service   services.ILocationService
	Publisher rabbitmq.IPublisher
}

func NewSubscriber(
	client mqtt.Client,
	service services.ILocationService,
	publisher rabbitmq.IPublisher,
) ISubscriber {
	return &subscriber{
		Client:    client,
		Service:   service,
		Publisher: publisher,
	}
}

func (s *subscriber) StartSubscriber() {
	topic := "/fleet/vehicle/+/location"

	token := s.Client.Subscribe(topic, 1, func(c mqtt.Client, m mqtt.Message) {
		var payload dto.VehicleLocation

		if err := json.Unmarshal(m.Payload(), &payload); err != nil {
			log.Println("invalid payload:", err)
			return
		}

		// Save to database
		s.Service.SaveLocation(payload)

		// Event Geofence
		event := createGeofenceEvent(payload)

		// Send event to RabbitMQ
		if err := s.Publisher.PublishGeofenceEvent(event); err != nil {
			log.Printf("Failed to send event to RabbitMQ: %v", err)
		}
	})

	token.Wait()
	if token.Error() != nil {
		log.Println("subscribe error:", token.Error())
	}

	log.Println("MQTT Subscriber started")
}

func (s *subscriber) StopSubscriber() {
	// Close publisher
	if s.Publisher != nil {
		s.Publisher.Close()
	}

	// Disconnect MQTT
	s.Client.Disconnect(250)
}

func createGeofenceEvent(location dto.VehicleLocation) dto.GeofenceEvent {
	return dto.GeofenceEvent{
		VehicleID: location.VehicleID,
		Event:     "geofence_entry",
		Location: dto.GeoLocation{
			Latitude:  location.Latitude,
			Longitude: location.Longitude,
		},
		Timestamp: location.Timestamp,
	}
}
