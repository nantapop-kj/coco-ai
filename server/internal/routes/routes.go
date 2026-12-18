package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
	ihandler "github.com/nantapop-kj/coco-ai/server/internal/interfaces/handler"
	"github.com/nantapop-kj/coco-ai/server/internal/routes/gateway"
	"github.com/nantapop-kj/coco-ai/server/internal/routes/health"
)

type Handlers struct {
	Gateway ihandler.GatewayHandler
}

func Register(app *fiber.App, h Handlers) {
	health.Register(app)

	api := app.Group("/api/v1")
	gateway.Register(api, h.Gateway)

	app.Use(func(c *fiber.Ctx) error {
		return helper.NotFound("route not found: " + c.Method() + " " + c.Path())
	})
}
