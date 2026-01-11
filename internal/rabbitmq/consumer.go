package rabbitmq

import (
	"encoding/json"
	"log"
	"manajemen-armada/internal/config"
	"manajemen-armada/internal/dto"

	amqp "github.com/rabbitmq/amqp091-go"
)

func StartGeofenceConsumer(conn *amqp.Connection) {
	// Create channel
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	// Queue Declare
	q, err := ch.QueueDeclare(
		config.GeofenceQueue, // name
		true,                 // durable
		false,                // delete when unused
		false,                // exclusive
		false,                // no-wait
		nil,                  // arguments
	)
	if err != nil {
		log.Fatal(err)
	}

	// Bind queue to exchange
	err = ch.QueueBind(
		q.Name,              // queue name
		"",                  // routing key
		config.ExchangeName, // exchange
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Waiting for geofence messages from RabbitMQ...")

	// Loop to receive messages
	for msg := range msgs {
		var event dto.GeofenceEvent
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			log.Printf("Failed to parse message: %v", err)
			continue
		}

		log.Printf("Event received: %s at (%f, %f) on %d",
			event.VehicleID,
			event.Location.Latitude,
			event.Location.Longitude,
			event.Timestamp,
		)
	}
}
