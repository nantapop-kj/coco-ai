package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
)

func GetHealth(c *fiber.Ctx) error {
	return helper.OKMessage(c, "coco-ai is running")
}
