package main

import (
	"log"
	"os"

	"vehicle-system/shared/database"
	"vehicle-system/shared/models"
	"vehicle-system/services/ingest/internal/mqtt"
	"vehicle-system/services/ingest/internal/repository"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	err := godotenv.Load(".env.docker")
	if err != nil {
		log.Println("no .env file found")
	}

	// connect DB
	db, err := database.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewVehicleLocationRepository(db)

	// connect MQTT
	broker := "tcp://" + os.Getenv("MQTT_HOST") + ":" + os.Getenv("MQTT_PORT")
	client := mqtt.NewClient(broker)

	// subscribe
	mqtt.Subscribe(client, "vehicles/location", func(msg mqtt.VehicleMessage) {
		log.Println("received:", msg)

		data := models.VehicleLocation{
			VehicleID: msg.VehicleID,
			Latitude:  msg.Latitude,
			Longitude: msg.Longitude,
		}

		err := repo.Insert(&data)
		if err != nil {
			log.Println("DB insert error:", err)
		} else {
			log.Println("insert success")
		}
	})

	select {} // keep running
}