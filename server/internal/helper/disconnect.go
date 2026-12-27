package helper

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

func CancelOnDisconnect(c *fiber.Ctx, cancel context.CancelFunc) {
	conn := c.Context().Conn()
	if conn == nil {
		return
	}

	c.Set(fiber.HeaderConnection, "close")

	go func() {
		buf := make([]byte, 1)
		for {
			if _, err := conn.Read(buf); err != nil {
				cancel()
				return
			}
		}
	}()
}
