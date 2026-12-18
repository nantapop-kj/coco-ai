package repository

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
	irepository "github.com/nantapop-kj/coco-ai/server/internal/interfaces/repository"
)

type ollamaRepository struct {
	baseURL string
	http    *http.Client
}

func NewOllamaRepository(baseURL string, client *http.Client) irepository.OllamaRepository {
	return &ollamaRepository{baseURL: baseURL, http: client}
}

func (r *ollamaRepository) Send(ctx context.Context, method, path string, body []byte) (*dto.UpstreamResponse, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, r.baseURL+path, rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := r.http.Do(req)
	if err != nil {
		return nil, err
	}

	return &dto.UpstreamResponse{
		StatusCode:  resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		Body:        resp.Body,
	}, nil
}
