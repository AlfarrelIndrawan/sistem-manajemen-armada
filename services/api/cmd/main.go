package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"vehicle-system/services/api/internal/handler"
	"vehicle-system/services/api/internal/repository"
	"vehicle-system/shared/database"
)

func main() {
	godotenv.Load(".env.docker")

	db, err := database.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewVehicleRepository(db)

	h := handler.NewVehicleHandler(repo)

	app := fiber.New()

	app.Get("/vehicles/:vehicle_id/location", h.GetLastLocation)
	app.Get("/vehicles/:vehicle_id/history", h.GetHistory)

	log.Println("API running on :8080")
	app.Listen(":8080")
}
