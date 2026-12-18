package service

import (
	"context"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
)

type GatewayService interface {
	CreateChatCompletion(ctx context.Context, body []byte) (*dto.UpstreamResponse, bool, error)
	CreateEmbedding(ctx context.Context, body []byte) (*dto.UpstreamResponse, error)
	GetModels(ctx context.Context) (*dto.UpstreamResponse, error)
}
