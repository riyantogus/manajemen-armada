package rabbitmq

import (
	"encoding/json"
	"log"
	"time"

	"manajemen-armada/internal/config"
	"manajemen-armada/internal/dto"
	"manajemen-armada/internal/utils"

	amqp "github.com/rabbitmq/amqp091-go"
)

type IPublisher interface {
	PublishGeofenceEvent(event dto.GeofenceEvent) error
	Close()
}

type publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewPublisher(url string) (IPublisher, error) {
	// Connect to RabbitMQ
	conn, err := utils.ConnectWithRetry(url)
	if err != nil {
		log.Fatalf("Failed to connect after several attempts: %v", err)
	}

	// Create channel
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Declare exchange
	err = ch.ExchangeDeclare(
		config.ExchangeName, // nama exchange
		"topic",             // tipe exchange
		true,                // durable
		false,               // auto-delete
		false,               // internal
		false,               // no-wait
		nil,                 // arguments
	)
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &publisher{
		conn:    conn,
		channel: ch,
	}, nil
}

func (p *publisher) PublishGeofenceEvent(event dto.GeofenceEvent) error {
	// Convert event ke JSON
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// Publish to RabbitMQ
	err = p.channel.Publish(
		config.ExchangeName, // exchange
		"",                  // routing key
		false,               // mandatory
		false,               // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err == nil {
		log.Printf("RabbitMQ Geofence event published: %s at %s",
			event.VehicleID,
			time.Unix(event.Timestamp, 0).Format(time.RFC3339))
	} else {
		log.Printf("RabbitMQ Failed to publish event: %v", err)
	}

	return err
}

func (p *publisher) Close() {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}
