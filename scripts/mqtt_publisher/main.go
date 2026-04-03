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

func main() {
	godotenv.Load(".env")
	broker := "tcp://" + os.Getenv("MQTT_HOST") + ":" + os.Getenv("MQTT_PORT")
	fmt.Println(broker)

	opts := mqtt.NewClientOptions().AddBroker(broker)
	opts.SetClientID("vehicle-simulator")

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	fmt.Println("Connected to MQTT")

	// titik awal (sekitar Jakarta)
	lat := -6.2090
	lng := 106.8460

	for {
		vehicleIDs := []string{"B1234XYZ", "B5678ABC", "B9999ZZZ"}
		vehicleID := vehicleIDs[rand.Intn(len(vehicleIDs))]

		// 🔥 simulasi gerak random kecil
		lat += (rand.Float64() - 0.5) * 0.0002
		lng += (rand.Float64() - 0.5) * 0.0002

		payload := Payload{
			VehicleID: vehicleID,
			Latitude:  lat,
			Longitude: lng,
			Timestamp: time.Now().Unix(),
		}

		body, _ := json.Marshal(payload)

		topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)

		token := client.Publish(topic, 0, false, body)
		token.Wait()

		fmt.Println("Published:", string(body))

		time.Sleep(2 * time.Second)
	}
}
