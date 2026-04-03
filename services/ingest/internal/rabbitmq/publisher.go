package rabbitmq

import (
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	Channel *amqp.Channel
}

func (p *Publisher) PublishGeofence(event interface{}) error {
	body, _ := json.Marshal(event)

	return p.Channel.Publish(
		"fleet.events",    // exchange
		"geofence_alerts", // routing key
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
