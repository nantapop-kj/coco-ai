package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/nantapop-kj/coco-ai/server/internal/bootstrap"
	"github.com/nantapop-kj/coco-ai/server/internal/middleware"
	"github.com/nantapop-kj/coco-ai/server/internal/routes"
)

func main() {
	deps, err := bootstrap.InitDependencies(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer deps.Close()

	cfg := deps.Config
	addr := ":" + cfg.ServerPort

	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		ErrorHandler:          middleware.ErrorHandler,
		BodyLimit:             32 * 1024 * 1024,
		DisableStartupMessage: true,
	})
	app.Use(recover.New())

	routes.Register(app, deps.Handlers)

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
		log.Println(err)
	}
}
