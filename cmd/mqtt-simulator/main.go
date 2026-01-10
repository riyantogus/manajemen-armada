package main

import (
	"encoding/json"
	"log"
	"manajemen-armada/internal/dto"
	"math/rand"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	TOPIC      = "/fleet/vehicle/B1234XYZ/location"
	VEHICLE_ID = "B1234XYZ"
	CENTER_LAT = -6.2088
	CENTER_LON = 106.8456
)

func main() {
	broker := os.Getenv("MQTT_BROKER")
	if broker == "" {
		broker = "tcp://localhost:1883"
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID("vehicle-simulator")
	opts.SetCleanSession(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Failed to connect to MQTT:", token.Error())
	}
	defer client.Disconnect(250)

	log.Println("Connected to MQTT broker")

	for {
		// Generate random location near center
		lat := CENTER_LAT + (rand.Float64()-0.5)*0.01
		lon := CENTER_LON + (rand.Float64()-0.5)*0.01

		msg := dto.VehicleLocation{
			VehicleID: VEHICLE_ID,
			Latitude:  lat,
			Longitude: lon,
			Timestamp: time.Now().Unix(),
		}

		payload, err := json.Marshal(msg)
		if err != nil {
			log.Println("failed to marshal payload:", err)
			return
		}

		token := client.Publish(TOPIC, 1, false, payload)
		if token.Wait() && token.Error() != nil {
			log.Printf("Failed to publish: %v", token.Error())
			continue
		}

		time.Sleep(2 * time.Second)
	}
}
