package mqtt

import (
	"os"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func NewClientOptions(clientID string) *mqtt.ClientOptions {
	broker := os.Getenv("MQTT_BROKER")
	if broker == "" {
		broker = "tcp://localhost:1883"
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(clientID)
	opts.SetCleanSession(true)

	return opts
}
