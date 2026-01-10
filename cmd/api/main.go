package main

import (
	"log"
	"manajemen-armada/internal/database"
	"manajemen-armada/internal/handlers"
	"manajemen-armada/internal/repositories"
	"manajemen-armada/internal/services"

	internalMQTT "manajemen-armada/internal/mqtt"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.SetupDatabaseConnection()
	defer database.CloseDatabaseConnection(db)

	// init layer
	repo := repositories.NewLocationRepository(db)
	service := services.NewLocationService(repo)
	handler := handlers.NewLocationHandler(service)

	// MQTT client
	opts := internalMQTT.NewClientOptions("location-subscriber")
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Failed to connect to MQTT:", token.Error())
	}

	// MQTT subscriber
	subscriber := internalMQTT.NewSubcriber(client, service)
	subscriber.StartSubscriber()
	defer subscriber.StopSubscriber()

	// Gin
	r := gin.Default()
	r.GET("/vehicles/:vehicle_id/location", handler.GetLastLocation)
	r.GET("/vehicles/:vehicle_id/history", handler.GetLocationHistory)

	r.Run(":8080")
}
