package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"vehicle-system/services/api/internal/repository"
	"vehicle-system/services/api/internal/service"
)

type VehicleHandler struct {
	repo *repository.VehicleRepository
	rmq  *service.RabbitMQ
}

func NewVehicleHandler(r *repository.VehicleRepository, rmq *service.RabbitMQ) *VehicleHandler {
	return &VehicleHandler{repo: r, rmq: rmq}
}

func (h *VehicleHandler) GetVehicles(c *fiber.Ctx) error {
	data, err := h.repo.GetAll()
	if err != nil {
		return c.Status(500).JSON(err)
	}
	return c.JSON(data)
}

func (h *VehicleHandler) CheckRadius(c *fiber.Ctx) error {
	lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
	lon, _ := strconv.ParseFloat(c.Query("lon"), 64)
	radius, _ := strconv.ParseFloat(c.Query("radius"), 64)

	vehicles, _ := h.repo.GetAll()

	var result []interface{}

	for _, v := range vehicles {
		dist := service.Haversine(lat, lon, v.Latitude, v.Longitude)

		if dist <= radius {
			h.rmq.Publish("vehicle inside radius: " + v.VehicleID)
			result = append(result, v)
		}
	}

	return c.JSON(result)
}