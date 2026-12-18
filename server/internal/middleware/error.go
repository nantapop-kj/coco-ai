package middleware

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	status, msg := fiber.StatusInternalServerError, "internal server error"

	var fe *fiber.Error
	if ae := helper.AsAppError(err); ae != nil {
		status, msg = ae.Status, ae.Message
	} else if errors.As(err, &fe) {
		status, msg = fe.Code, fe.Message
	} else {
		log.Printf("unhandled error on %s %s: %v", c.Method(), c.Path(), err)
	}

	return helper.Fail(c, status, msg)
}
