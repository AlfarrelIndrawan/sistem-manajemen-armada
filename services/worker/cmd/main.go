package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"vehicle-system/services/worker/internal/consumer"
)

func main() {
	godotenv.Load(".env.docker")

	url := "amqp://guest:guest@" + os.Getenv("RABBITMQ_HOST") + ":5672/"

	c := consumer.NewConsumer(url)

	log.Println("Worker started...")
	c.Start()
}