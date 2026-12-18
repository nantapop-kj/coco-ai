package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
	"github.com/nantapop-kj/coco-ai/server/internal/helper"
	irepository "github.com/nantapop-kj/coco-ai/server/internal/interfaces/repository"
	iservice "github.com/nantapop-kj/coco-ai/server/internal/interfaces/service"
)

const (
	pathChatCompletions = "/v1/chat/completions"
	pathEmbeddings      = "/v1/embeddings"
	pathModels          = "/v1/models"
)

type gatewayService struct {
	llm          irepository.OllamaRepository
	defaultModel string
}

func NewGatewayService(llm irepository.OllamaRepository, defaultModel string) iservice.GatewayService {
	return &gatewayService{llm: llm, defaultModel: defaultModel}
}

func (s *gatewayService) prepareRequest(body []byte, in any) (map[string]any, error) {
	req, err := helper.ParseJSONObject(body)
	if err != nil {
		return nil, err
	}

	if err := helper.BindJSON(body, in); err != nil {
		return nil, err
	}

	if m, ok := req["model"].(string); !ok || strings.TrimSpace(m) == "" {
		req["model"] = s.defaultModel
	}

	return req, nil
}

func (s *gatewayService) send(ctx context.Context, method, path string, payload map[string]any) (*dto.UpstreamResponse, error) {
	var data []byte
	if payload != nil {
		var err error
		if data, err = json.Marshal(payload); err != nil {
			return nil, err
		}
	}

	resp, err := s.llm.Send(ctx, method, path, data)
	if err != nil {
		return nil, helper.UpstreamError(err)
	}

	return resp, nil
}

func (s *gatewayService) CreateChatCompletion(ctx context.Context, body []byte) (*dto.UpstreamResponse, bool, error) {
	var in dto.ChatCompletionRequest
	req, err := s.prepareRequest(body, &in)
	if err != nil {
		return nil, false, err
	}

	resp, err := s.send(ctx, http.MethodPost, pathChatCompletions, req)
	return resp, in.Stream, err
}

func (s *gatewayService) CreateEmbedding(ctx context.Context, body []byte) (*dto.UpstreamResponse, error) {
	var in dto.EmbeddingRequest
	req, err := s.prepareRequest(body, &in)
	if err != nil {
		return nil, err
	}

	return s.send(ctx, http.MethodPost, pathEmbeddings, req)
}

func (s *gatewayService) GetModels(ctx context.Context) (*dto.UpstreamResponse, error) {
	return s.send(ctx, http.MethodGet, pathModels, nil)
}
