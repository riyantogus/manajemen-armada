package main

import (
	"encoding/json"
	"fmt"
	"log"
	"manajemen-armada/internal/dto"
	"math/rand"
	"time"

	internalMQTT "manajemen-armada/internal/mqtt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	// MQTT client
	opts := internalMQTT.NewClientOptions("vehicle-simulator")
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Failed to connect to MQTT:", token.Error())
	}
	defer client.Disconnect(250)

	log.Println("Connected to MQTT broker")

	vehicleID := "B1234XYZ"
	centerLat := -6.2088
	centerLon := 106.8456

	topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)

	for {
		// Generate random location near center
		lat := centerLat + (rand.Float64()-0.5)*0.01
		lon := centerLon + (rand.Float64()-0.5)*0.01

		msg := dto.VehicleLocation{
			VehicleID: vehicleID,
			Latitude:  lat,
			Longitude: lon,
			Timestamp: time.Now().Unix(),
		}

		payload, err := json.Marshal(msg)
		if err != nil {
			log.Println("failed to marshal payload:", err)
			return
		}

		log.Printf("Publishing: %s at (%f, %f) on %d",
			msg.VehicleID,
			msg.Latitude,
			msg.Longitude,
			msg.Timestamp,
		)

		token := client.Publish(topic, 1, false, payload)
		if token.Wait() && token.Error() != nil {
			log.Printf("Failed to publish: %v", token.Error())
			continue
		}

		time.Sleep(2 * time.Second)
	}
}
