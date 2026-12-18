package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/nantapop-kj/coco-ai/server/internal/config"
	"github.com/nantapop-kj/coco-ai/server/internal/handler"
	"github.com/nantapop-kj/coco-ai/server/internal/httpclient"
	"github.com/nantapop-kj/coco-ai/server/internal/middleware"
	"github.com/nantapop-kj/coco-ai/server/internal/repository"
	"github.com/nantapop-kj/coco-ai/server/internal/routes"
	"github.com/nantapop-kj/coco-ai/server/internal/service"
)

func main() {
	cfg := config.Load()
	addr := ":" + cfg.ServerPort

	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		ErrorHandler:          middleware.ErrorHandler,
		BodyLimit:             32 * 1024 * 1024,
		DisableStartupMessage: true,
	})
	app.Use(recover.New())

	llm := repository.NewOllamaRepository(
		cfg.Ollama.URL,
		httpclient.New(cfg.Ollama.RequestTimeout),
	)
	gateway := service.NewGatewayService(llm, cfg.Ollama.DefaultModel)

	routes.Register(app, routes.Handlers{
		Gateway: handler.NewGatewayHandler(gateway),
	})

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		log.Println("shutting down...")
		_ = app.Shutdown()
	}()

	log.Printf("%s [%s] listening on %s (ollama=%s, default model=%s)",
		cfg.AppName,
		cfg.AppEnv,
		addr,
		cfg.Ollama.URL,
		cfg.Ollama.DefaultModel,
	)

	if err := app.Listen(addr); err != nil {
		log.Fatal(err)
	}
}
