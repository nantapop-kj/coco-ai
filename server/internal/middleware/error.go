package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
	"github.com/nantapop-kj/coco-ai/server/internal/logger"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	status, msg := fiber.StatusInternalServerError, "internal server error"

	var fe *fiber.Error
	if ae := helper.AsAppError(err); ae != nil {
		status, msg = ae.Status, ae.Message
	} else if errors.As(err, &fe) {
		status, msg = fe.Code, fe.Message
	} else {
		logger.Failed("unhandled error", err)
	}

	return helper.Fail(c, status, msg)
}
