package consumer

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewConsumer(url string) *Consumer {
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

	return &Consumer{conn: conn, ch: ch}
}

func (c *Consumer) Start() {
	// declare queue (harus sama dengan publisher)
	q, err := c.ch.QueueDeclare(
		"vehicle_events",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	msgs, err := c.ch.Consume(
		q.Name,
		"",
		true, // auto-ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Worker listening to queue...")

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Println("Received event:", string(d.Body))
		}
	}()

	<-forever
}
