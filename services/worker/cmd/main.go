package main

import (
	"log"
	"os"

	"vehicle-system/services/worker/internal/consumer"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env.docker")

	url := "amqp://guest:guest@" + os.Getenv("RABBITMQ_HOST") + ":" + os.Getenv("RABBITMQ_PORT") + "/"

	c := consumer.NewConsumer(url)

	log.Println("Worker started...")
	c.Start()
}
