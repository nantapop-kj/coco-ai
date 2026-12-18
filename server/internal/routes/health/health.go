package health

import (
	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/handler"
)

func Register(r fiber.Router) {
	r.Get("/health", handler.GetHealth)
}
