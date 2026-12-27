package helper

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
	"github.com/nantapop-kj/coco-ai/server/internal/enums"
	"github.com/nantapop-kj/coco-ai/server/internal/logger"
)

func GatewayFail(c *fiber.Ctx, err error) error {
	status, code, msg := fiber.StatusInternalServerError, enums.ErrInternal, "internal server error"

	var fe *fiber.Error
	if ae := AsAppError(err); ae != nil {
		status, code, msg = ae.Status, ae.Code, ae.Message
	} else if errors.As(err, &fe) {
		status, code, msg = fe.Code, codeForStatus(fe.Code), fe.Message
	} else {
		logger.Failed("unhandled error", err)
	}

	errType := enums.ErrTypeAPI
	if status < fiber.StatusInternalServerError {
		errType = enums.ErrTypeInvalidRequest
	}

	return c.Status(status).JSON(dto.GatewayErrorResponse{
		Error: dto.GatewayErrorDetail{
			Message: msg,
			Type:    string(errType),
			Code:    string(code),
		},
	})
}

func codeForStatus(status int) enums.ErrorCode {
	switch {
	case status == fiber.StatusNotFound:
		return enums.ErrNotFound
	case status < fiber.StatusInternalServerError:
		return enums.ErrInvalidRequest
	default:
		return enums.ErrInternal
	}
}
