package service

import (
	"context"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
)

type HealthService interface {
	Check(ctx context.Context) dto.HealthResponse
}
