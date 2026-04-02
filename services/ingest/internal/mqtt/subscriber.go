package mqtt

import (
	"encoding/json"
	"log"
	"strings"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type VehicleMessage struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

func extractVehicleID(topic string) string {
	parts := strings.Split(topic, "/")
	if len(parts) >= 5 {
		return parts[3] // /fleet/vehicle/{id}/location
	}
	return ""
}

func Subscribe(client mqtt.Client, topic string, handler func(VehicleMessage)) {
	client.Subscribe(topic, 0, func(c mqtt.Client, m mqtt.Message) {
		var msg VehicleMessage

		err := json.Unmarshal(m.Payload(), &msg)
		if err != nil {
			log.Println("invalid message:", err)
			return
		}

		// Get Vehicle ID from topic
		topicVehicleID := extractVehicleID(m.Topic())

		// Validate Input Format
		if msg.Latitude == 0 || msg.Longitude == 0 {
			log.Println("invalid coordinate data")
			return
		}

		if msg.Timestamp == 0 {
			log.Println("missing timestamp")
			return
		}

		// Validate topic input with payload input
		if msg.VehicleID != "" && msg.VehicleID != topicVehicleID {
			log.Println("vehicle_id mismatch! topic:", topicVehicleID, "payload:", msg.VehicleID)
			return
		}

		// Use ID from topic
		msg.VehicleID = topicVehicleID

		handler(msg)
	})
}
