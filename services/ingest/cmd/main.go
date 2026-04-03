package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"vehicle-system/services/ingest/internal/mqtt"
	"vehicle-system/services/ingest/internal/rabbitmq"
	"vehicle-system/services/ingest/internal/repository"
	"vehicle-system/services/ingest/internal/service"
	"vehicle-system/shared/database"
	"vehicle-system/shared/models"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	// load env
	err := godotenv.Load(".env.docker")
	if err != nil {
		log.Println("no .env file found")
	}

	// LOAD GEOFENCE CONFIG
	geoLat, _ := strconv.ParseFloat(os.Getenv("GEOFENCE_LAT"), 64)
	geoLng, _ := strconv.ParseFloat(os.Getenv("GEOFENCE_LNG"), 64)
	geoRadius, _ := strconv.ParseFloat(os.Getenv("GEOFENCE_RADIUS"), 64)

	log.Println("Geofence loaded:", geoLat, geoLng, geoRadius)

	// connect DB
	db, err := database.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}
	repo := repository.NewVehicleLocationRepository(db)

	// CONNECT RABBITMQ
	rabbitURL := os.Getenv("RABBITMQ_URL")

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatal("RabbitMQ connection error:", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Channel error:", err)
	}

	// declare exchange + queue
	err = ch.ExchangeDeclare(
		"fleet.events",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	_, err = ch.QueueDeclare(
		"geofence_alerts",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	publisher := &rabbitmq.Publisher{Channel: ch}

	// connect MQTT
	broker := "tcp://" + os.Getenv("MQTT_HOST") + ":" + os.Getenv("MQTT_PORT")
	client := mqtt.NewClient(broker)

	// state for anti-spam
	var vehicleState = map[string]bool{}

	// subscribe
	mqtt.Subscribe(client, "/fleet/vehicle/+/location", func(msg mqtt.VehicleMessage) {
		log.Println("received:", msg)

		// 1. Save Vehicle Location to DB
		data := models.VehicleLocation{
			VehicleID: msg.VehicleID,
			Latitude:  msg.Latitude,
			Longitude: msg.Longitude,
			CreatedAt: time.Unix(msg.Timestamp, 0),
		}

		err := repo.Insert(&data)
		if err != nil {
			log.Println("DB insert error:", err)
		}

		// Calculate vehicle distance to GeoFence
		dist := service.DistanceInMeters(
			msg.Latitude,
			msg.Longitude,
			geoLat,
			geoLng,
		)

		inside := dist <= geoRadius
		prev := vehicleState[msg.VehicleID]

		// Trigger the geofence only when vehicle enter the 50M perimeter
		if inside && !prev {
			log.Println("🚨 GEOFENCE ENTRY")

			event := map[string]interface{}{
				"vehicle_id": msg.VehicleID,
				"event":      "geofence_entry",
				"location": map[string]float64{
					"latitude":  msg.Latitude,
					"longitude": msg.Longitude,
				},
				"timestamp": msg.Timestamp,
			}

			err := publisher.PublishGeofence(event)
			if err != nil {
				log.Println("rabbit publish error:", err)
			}
		}

		vehicleState[msg.VehicleID] = inside
	})

	select {} // keep running
}
