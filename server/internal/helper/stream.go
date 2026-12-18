package helper

import (
	"bufio"
	"bytes"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
)

func UpstreamSSE(c *fiber.Ctx, resp *dto.UpstreamResponse, onDone func()) error {
	c.Status(resp.StatusCode)
	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set(fiber.HeaderConnection, "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		defer onDone()
		defer resp.Body.Close()

		pipeSSE(bufio.NewReader(resp.Body), w)
	})

	return nil
}

func pipeSSE(r *bufio.Reader, w *bufio.Writer) {
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 {
			if _, werr := w.Write(line); werr != nil {
				return
			}

			if len(bytes.TrimSpace(line)) == 0 {
				if ferr := w.Flush(); ferr != nil {
					return
				}
			}
		}

		if err != nil {
			_ = w.Flush()
			return
		}
	}
}
