package helper

import (
	"errors"
	"fmt"

	"github.com/nantapop-kj/coco-ai/server/internal/enums"
)

type AppError struct {
	Status  int
	Code    enums.ErrorCode
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NewError(status int, code enums.ErrorCode, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func AsAppError(err error) *AppError {
	var e *AppError
	if errors.As(err, &e) {
		return e
	}

	return nil
}

func BadRequest(code enums.ErrorCode, msg string) *AppError {
	return NewError(400, code, msg)
}

func NotFound(msg string) *AppError {
	return NewError(404, enums.ErrNotFound, msg)
}

func BadGateway(msg string) *AppError {
	return NewError(502, enums.ErrUpstreamUnavailable, msg)
}

func GatewayTimeout(msg string) *AppError {
	return NewError(504, enums.ErrUpstreamTimeout, msg)
}
