package service

import (
	"context"

	"github.com/nantapop-kj/coco-ai/server/internal/dto"
	irepository "github.com/nantapop-kj/coco-ai/server/internal/interfaces/repository"
	iservice "github.com/nantapop-kj/coco-ai/server/internal/interfaces/service"
)

const (
	healthOK       = "ok"
	healthDown     = "down"
	healthDegraded = "degraded"
)

type healthService struct {
	llm            irepository.OllamaRepository
	maxConcurrency int
}

func NewHealthService(llm irepository.OllamaRepository, maxConcurrency int) iservice.HealthService {
	return &healthService{llm: llm, maxConcurrency: maxConcurrency}
}

func (s *healthService) Check(ctx context.Context) dto.HealthResponse {
	res := dto.HealthResponse{
		Status: healthOK,
		Server: healthOK,
		Ollama: dto.OllamaHealth{Status: healthOK},
		Queue:  dto.QueueHealth{MaxConcurrency: s.maxConcurrency},
	}

	version, err := s.llm.Version(ctx)
	if err != nil {
		res.Status = healthDegraded
		res.Ollama.Status = healthDown
		return res
	}

	res.Ollama.Version = version
	return res
}
