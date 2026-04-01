package mqtt

import (
	"encoding/json"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type VehicleMessage struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func Subscribe(client mqtt.Client, topic string, handler func(VehicleMessage)) {
	client.Subscribe(topic, 0, func(c mqtt.Client, m mqtt.Message) {
		var msg VehicleMessage

		err := json.Unmarshal(m.Payload(), &msg)
		if err != nil {
			log.Println("invalid message:", err)
			return
		}

		handler(msg)
	})
}