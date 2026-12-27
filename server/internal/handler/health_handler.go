package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/nantapop-kj/coco-ai/server/internal/helper"
	ihandler "github.com/nantapop-kj/coco-ai/server/internal/interfaces/handler"
	iservice "github.com/nantapop-kj/coco-ai/server/internal/interfaces/service"
)

const healthTimeout = 2 * time.Second

type healthHandler struct {
	svc iservice.HealthService
}

func NewHealthHandler(svc iservice.HealthService) ihandler.HealthHandler {
	return &healthHandler{svc: svc}
}

func (h *healthHandler) GetHealth(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), healthTimeout)
	defer cancel()

	return helper.OK(c, h.svc.Check(ctx))
}
