package consumer

import (
	"encoding/json"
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
	// ✅ declare exchange
	err := c.ch.ExchangeDeclare(
		"fleet.events",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Exchange declare error:", err)
	}

	// ✅ declare queue
	q, err := c.ch.QueueDeclare(
		"geofence_alerts",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Queue declare error:", err)
	}

	// ✅ bind queue ke exchange
	err = c.ch.QueueBind(
		q.Name,
		"geofence_alerts", // routing key
		"fleet.events",
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Queue bind error:", err)
	}

	// ✅ consume
	msgs, err := c.ch.Consume(
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Consume error:", err)
	}

	log.Println("🚀 Worker listening to geofence_alerts...")

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Println("📩 Geofence Event:", string(d.Body))
			var event map[string]interface{}
			json.Unmarshal(d.Body, &event)

			log.Println("Vehicle:", event["vehicle_id"])
		}
	}()

	<-forever
}
