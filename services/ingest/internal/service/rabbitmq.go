package service

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewRabbitMQ(url string) *RabbitMQ {
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}

		log.Println("Waiting for RabbitMQ...", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("RabbitMQ connection error:", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Channel error:", err)
	}

	log.Println("Connected to RabbitMQ")

	return &RabbitMQ{conn: conn, ch: ch}
}

func (r *RabbitMQ) Publish(message string) {
	err := r.ch.Publish(
		"",
		"vehicle_events",
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		},
	)

	if err != nil {
		log.Println("publish error:", err)
	}
}
