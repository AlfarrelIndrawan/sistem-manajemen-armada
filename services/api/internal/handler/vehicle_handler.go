package handler

import (
	"strconv"

	"vehicle-system/services/api/internal/repository"
	"vehicle-system/services/api/internal/service"

	"github.com/gofiber/fiber/v2"
)

type VehicleHandler struct {
	repo *repository.VehicleRepository
	rmq  *service.RabbitMQ
}

func NewVehicleHandler(r *repository.VehicleRepository, rmq *service.RabbitMQ) *VehicleHandler {
	return &VehicleHandler{repo: r, rmq: rmq}
}

func (h *VehicleHandler) GetLastLocation(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicle_id")

	data, err := h.repo.GetLastLocation(vehicleID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "vehicle not found",
		})
	}

	return c.JSON(fiber.Map{
		"vehicle_id": data.VehicleID,
		"latitude":   data.Latitude,
		"longitude":  data.Longitude,
		"timestamp":  data.CreatedAt.Unix(),
	})
}

func (h *VehicleHandler) GetHistory(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicle_id")

	var startPtr *int64
	var endPtr *int64

	// parse start
	if startStr := c.Query("start"); startStr != "" {
		start, err := strconv.ParseInt(startStr, 10, 64)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid start",
			})
		}
		startPtr = &start
	}

	// parse end
	if endStr := c.Query("end"); endStr != "" {
		end, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid end",
			})
		}
		endPtr = &end
	}

	// validasi range
	if startPtr != nil && endPtr != nil && *startPtr > *endPtr {
		return c.Status(400).JSON(fiber.Map{
			"error": "start must be before end",
		})
	}

	data, err := h.repo.GetHistory(vehicleID, startPtr, endPtr)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to fetch data",
		})
	}

	if len(data) == 0 {
		return c.Status(404).JSON(fiber.Map{
			"error": "no data found",
		})
	}

	response := make([]fiber.Map, 0, len(data))
	for _, d := range data {
		response = append(response, fiber.Map{
			"vehicle_id": d.VehicleID,
			"latitude":   d.Latitude,
			"longitude":  d.Longitude,
			"timestamp":  d.CreatedAt.Unix(),
		})
	}

	return c.JSON(response)
}
