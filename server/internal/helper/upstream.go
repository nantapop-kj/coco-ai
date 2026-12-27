package helper

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
	"github.com/nantapop-kj/coco-ai/server/internal/enums"
)

const (
	msgUpstreamUnavailable = "upstream model server is unavailable"
	msgUpstreamTimeout     = "upstream model server did not respond in time"
	msgUpstreamInvalidJSON = "upstream model server returned invalid JSON"
	msgUpstreamError       = "upstream model server returned an error"
)

func UpstreamError(err error) *AppError {
	if ae := AsAppError(err); ae != nil {
		return ae
	}

	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return GatewayTimeout(msgUpstreamTimeout)
	}

	return BadGateway(msgUpstreamUnavailable)
}

func UpstreamResponseJSON(c *fiber.Ctx, resp *dto.UpstreamResponse) error {
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return UpstreamError(err)
	}

	return UpstreamJSON(c, resp.StatusCode, data)
}

func UpstreamJSON(c *fiber.Ctx, status int, data []byte) error {
	if status >= 400 {
		return NewError(status, enums.ErrUpstreamError, upstreamMessage(data))
	}

	if !json.Valid(data) {
		return BadGateway(msgUpstreamInvalidJSON)
	}

	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return c.Status(status).Send(data)
}

func upstreamMessage(data []byte) string {
	var body dto.UpstreamErrorBody
	_ = json.Unmarshal(data, &body)

	var obj dto.UpstreamErrorDetail
	var str string
	raw := strings.TrimSpace(string(data))

	switch {
	case len(body.Error) > 0 && json.Unmarshal(body.Error, &obj) == nil && obj.Message != "":
		return obj.Message
	case len(body.Error) > 0 && json.Unmarshal(body.Error, &str) == nil && str != "":
		return str
	case raw != "":
		return raw
	default:
		return msgUpstreamError
	}
}
