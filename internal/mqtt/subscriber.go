package mqtt

import (
	"encoding/json"
	"log"

	"manajemen-armada/internal/dto"
	"manajemen-armada/internal/services"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type ISubscriber interface {
	StartSubscriber()
	StopSubscriber()
}

type subscriber struct {
	Client  mqtt.Client
	Service services.ILocationService
}

func NewSubcriber(client mqtt.Client, service services.ILocationService) ISubscriber {
	return &subscriber{
		Client:  client,
		Service: service,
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

		s.Service.SaveLocation(payload)
	})

	token.Wait()
	if token.Error() != nil {
		log.Println("subscribe error:", token.Error())
	}
}

func (s *subscriber) StopSubscriber() {
	s.Client.Disconnect(250)
}
