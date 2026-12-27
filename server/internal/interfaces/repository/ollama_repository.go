package repository

import (
	"context"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
)

type OllamaRepository interface {
	Send(ctx context.Context, method, path string, body []byte) (*dto.UpstreamResponse, error)
	Version(ctx context.Context) (string, error)
}
