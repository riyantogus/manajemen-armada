package main

import (
	"log"
	"manajemen-armada/internal/rabbitmq"
	"manajemen-armada/internal/utils"
)

func main() {
	const RabbitMQURL = "amqp://guest:guest@localhost:5672/"

	// Connect to RabbitMQ
	conn, err := utils.ConnectWithRetry(RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect after several attempts: %v", err)
	}
	defer conn.Close()

	rabbitmq.StartGeofenceConsumer(conn)
}
