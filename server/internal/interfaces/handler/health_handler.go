package handler

import "github.com/gofiber/fiber/v2"

type HealthHandler interface {
	GetHealth(c *fiber.Ctx) error
}
