package utils

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func ConnectWithRetry(url string) (*amqp.Connection, error) {
	const maxRetries = 10
	retryDelay := 2 * time.Second
	var connection *amqp.Connection

	for i := range maxRetries {
		conn, err := amqp.Dial(url)
		if err != nil {
			log.Printf("Failed to connect to RabbitMQ (attempt %d/%d): %v",
				i+1, maxRetries, err)

			if i < maxRetries-1 {
				log.Printf("Retrying in %v...", retryDelay)
				time.Sleep(retryDelay)
			}
			continue
		}

		log.Println("Successfully connected to RabbitMQ")
		connection = conn
		break
	}

	if connection == nil {
		return nil, amqp.ErrClosed
	}

	return connection, nil
}
