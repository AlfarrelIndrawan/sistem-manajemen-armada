package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
)

type Payload struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

type Vehicle struct {
	ID  string
	Lat float64
	Lng float64
}

func main() {
	godotenv.Load(".env")

	broker := "tcp://" + os.Getenv("MQTT_HOST") + ":" + os.Getenv("MQTT_PORT")
	fmt.Println("Broker:", broker)

	opts := mqtt.NewClientOptions().AddBroker(broker)
	opts.SetClientID("vehicle-simulator")

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	fmt.Println("Connected to MQTT")

	// location for each vehicle
	vehicles := []Vehicle{
		{"B1234XYZ", -6.2090, 106.8460},
		{"B5678ABC", -6.2100, 106.8470},
		{"B9999ZZZ", -6.2075, 106.8445},
	}

	for {
		for i := range vehicles {
			v := &vehicles[i]

			// random movement
			v.Lat += (rand.Float64() - 0.5) * 0.0002
			v.Lng += (rand.Float64() - 0.5) * 0.0002

			payload := Payload{
				VehicleID: v.ID,
				Latitude:  v.Lat,
				Longitude: v.Lng,
				Timestamp: time.Now().Unix(),
			}

			body, _ := json.Marshal(payload)

			topic := fmt.Sprintf("/fleet/vehicle/%s/location", v.ID)

			token := client.Publish(topic, 0, false, body)
			token.Wait()

			fmt.Println("Published:", string(body))
		}

		time.Sleep(2 * time.Second)
	}
}
