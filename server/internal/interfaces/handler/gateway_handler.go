package handler

import "github.com/gofiber/fiber/v2"

type GatewayHandler interface {
	CreateChatCompletion(c *fiber.Ctx) error
	CreateEmbedding(c *fiber.Ctx) error
	GetModels(c *fiber.Ctx) error
}
