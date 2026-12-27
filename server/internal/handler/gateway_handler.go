package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
	ihandler "github.com/nantapop-kj/coco-ai/server/internal/interfaces/handler"
	iservice "github.com/nantapop-kj/coco-ai/server/internal/interfaces/service"
)

type gatewayHandler struct {
	svc iservice.GatewayService
}

func NewGatewayHandler(svc iservice.GatewayService) ihandler.GatewayHandler {
	return &gatewayHandler{svc: svc}
}

func (h *gatewayHandler) CreateChatCompletion(c *fiber.Ctx) error {
	ctx, cancel := context.WithCancel(context.Background())
	helper.CancelOnDisconnect(c, cancel)

	resp, stream, err := h.svc.CreateChatCompletion(ctx, c.Body())
	if err != nil {
		cancel()
		return err
	}

	if stream && resp.StatusCode < 400 {
		return helper.UpstreamSSE(c, resp, cancel)
	}

	defer cancel()
	return helper.UpstreamResponseJSON(c, resp)
}

func (h *gatewayHandler) CreateEmbedding(c *fiber.Ctx) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	helper.CancelOnDisconnect(c, cancel)

	resp, err := h.svc.CreateEmbedding(ctx, c.Body())
	if err != nil {
		return err
	}

	return helper.UpstreamResponseJSON(c, resp)
}

func (h *gatewayHandler) GetModels(c *fiber.Ctx) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resp, err := h.svc.GetModels(ctx)
	if err != nil {
		return err
	}

	return helper.UpstreamResponseJSON(c, resp)
}
