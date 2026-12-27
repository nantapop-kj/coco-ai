package bootstrap

import (
	"context"
	"database/sql"

	"github.com/nantapop-kj/coco-ai/server/internal/config"
	"github.com/nantapop-kj/coco-ai/server/internal/db"
	"github.com/nantapop-kj/coco-ai/server/internal/handler"
	"github.com/nantapop-kj/coco-ai/server/internal/httpclient"
	"github.com/nantapop-kj/coco-ai/server/internal/logger"
	"github.com/nantapop-kj/coco-ai/server/internal/repository"
	"github.com/nantapop-kj/coco-ai/server/internal/routes"
	"github.com/nantapop-kj/coco-ai/server/internal/service"
)

type Dependencies struct {
	Config   *config.Config
	DB       *sql.DB
	Handlers routes.Handlers
}

func InitDependencies(ctx context.Context) (*Dependencies, error) {
	cfg := config.Load()

	database, err := db.Connect(ctx, cfg.Postgres)
	if err != nil {
		return nil, err
	}
	logger.Success("postgres connected")

	llm := repository.NewOllamaRepository(
		cfg.Ollama.URL,
		httpclient.New(cfg.Ollama.RequestTimeout),
	)
	gateway := service.NewGatewayService(llm, cfg.Ollama.DefaultModel)
	health := service.NewHealthService(llm, cfg.Queue.MaxConcurrency)

	return &Dependencies{
		Config: cfg,
		DB:     database,
		Handlers: routes.Handlers{
			Health:  handler.NewHealthHandler(health),
			Gateway: handler.NewGatewayHandler(gateway),
		},
	}, nil
}

func (d *Dependencies) Close() {
	if d.DB != nil {
		if err := d.DB.Close(); err != nil {
			logger.Failed("failed to close database", err)
		}
	}
}
