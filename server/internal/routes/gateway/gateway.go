package gateway

import (
	"github.com/gofiber/fiber/v2"

	ihandler "github.com/nantapop-kj/coco-ai/server/internal/interfaces/handler"
)

func Register(r fiber.Router, h ihandler.GatewayHandler) {
	r.Post("/chat/completions", h.CreateChatCompletion)
	r.Post("/embeddings", h.CreateEmbedding)
	r.Get("/models", h.GetModels)
}
