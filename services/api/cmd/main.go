package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"vehicle-system/shared/database"
	"vehicle-system/services/api/internal/handler"
	"vehicle-system/services/api/internal/repository"
	"vehicle-system/services/api/internal/service"
)

func main() {
	godotenv.Load(".env.docker")

	db, err := database.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewVehicleRepository(db)

	rmq := service.NewRabbitMQ("amqp://guest:guest@" + os.Getenv("RABBITMQ_HOST") + ":5672/")

	h := handler.NewVehicleHandler(repo, rmq)

	app := fiber.New()

	app.Get("/vehicles", h.GetVehicles)
	app.Get("/vehicles/check-radius", h.CheckRadius)

	log.Println("API running on :8080")
	app.Listen(":8080")
}