package service

import (
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func NewConnection() *amqp.Channel {
	url := buildURL()

	var conn *amqp.Connection
	var err error

	for {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}

		log.Println("🐇 Waiting for RabbitMQ...", err)
		time.Sleep(2 * time.Second)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("❌ Channel error:", err)
	}

	log.Println("✅ Connected to RabbitMQ")

	return ch
}

func buildURL() string {
	host := os.Getenv("RABBITMQ_HOST")
	port := os.Getenv("RABBITMQ_PORT")

	if host == "" {
		host = "rabbitmq"
	}
	if port == "" {
		port = "5672"
	}

	return "amqp://guest:guest@" + host + ":" + port + "/"
}
