package main

import (
	"context"
	"errors"
	"os/signal"
	"syscall"

	"user-age-api/config"
	"user-age-api/db/sqlc"
	"user-age-api/internal/handler"
	"user-age-api/internal/logger"
	appmiddleware "user-age-api/internal/middleware"
	"user-age-api/internal/models"
	"user-age-api/internal/repository"
	"user-age-api/internal/routes"
	"user-age-api/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	log, err := logger.New(cfg.AppEnv)
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = log.Sync()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}

	userQueries := sqlc.New(pool)
	userRepo := repository.NewUserRepository(userQueries)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, log)

	app := fiber.New(fiber.Config{
		AppName:      "user-age-api",
		ErrorHandler: errorHandler(log),
	})

	app.Use(recover.New())
	app.Use(appmiddleware.RequestID())
	app.Use(appmiddleware.RequestLogger(log))

	routes.Register(app, userHandler)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- app.Listen(":" + cfg.ServerPort)
	}()

	log.Info("server started", zap.String("port", cfg.ServerPort))

	select {
	case err := <-serverErr:
		if err != nil {
			log.Fatal("server stopped unexpectedly", zap.Error(err))
		}
	case <-ctx.Done():
		if err := app.ShutdownWithTimeout(cfg.ShutdownTimeout); err != nil {
			log.Error("failed to shutdown server cleanly", zap.Error(err))
		}
		log.Info("server stopped")
	}
}

func errorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		message := "internal server error"

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			status = fiberErr.Code
			message = fiberErr.Message
		}

		if status >= fiber.StatusInternalServerError {
			log.Error("unhandled request error", zap.Error(err), zap.String("requestId", appmiddleware.GetRequestID(c)))
		}

		return c.Status(status).JSON(models.ErrorResponse{
			Error:     message,
			RequestID: appmiddleware.GetRequestID(c),
		})
	}
}
