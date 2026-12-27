package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/nantapop-kj/coco-ai/server/internal/bootstrap"
	"github.com/nantapop-kj/coco-ai/server/internal/logger"
	"github.com/nantapop-kj/coco-ai/server/internal/middleware"
	"github.com/nantapop-kj/coco-ai/server/internal/routes"
)

func main() {
	deps, err := bootstrap.InitDependencies(context.Background())
	if err != nil {
		logger.Fatal("failed to initialize dependencies", err)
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

	app.Hooks().OnListen(func(ld fiber.ListenData) error {
		logger.Success("server started at port " + ld.Port)
		return nil
	})

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		logger.Info("shutting down")
		_ = app.Shutdown()
	}()

	if err := app.Listen(addr); err != nil {
		logger.Failed("server failed to start", err)
	}
}
