package helper

import (
	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
)

func OK(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(dto.DataResponse{
		Status: dto.StatusOK,
		Data:   data,
	})
}

func OKMessage(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusOK).JSON(dto.MessageResponse{
		Status:  dto.StatusOK,
		Message: msg,
	})
}

func Fail(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(dto.MessageResponse{
		Status:  dto.StatusError,
		Message: msg,
	})
}
