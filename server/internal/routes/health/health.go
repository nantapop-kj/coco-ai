package health

import (
	"github.com/gofiber/fiber/v2"

	ihandler "github.com/nantapop-kj/coco-ai/server/internal/interfaces/handler"
)

func Register(r fiber.Router, h ihandler.HealthHandler) {
	r.Get("/health", h.GetHealth)
}
