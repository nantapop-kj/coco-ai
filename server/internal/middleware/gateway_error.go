package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
)

func GatewayErrors(c *fiber.Ctx) error {
	if err := c.Next(); err != nil {
		return helper.GatewayFail(c, err)
	}

	return nil
}
