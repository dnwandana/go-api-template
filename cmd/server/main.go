package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dnwandana/go-api-template/internal/config"
	"github.com/dnwandana/go-api-template/internal/controllers"
	"github.com/dnwandana/go-api-template/internal/database"
	"github.com/dnwandana/go-api-template/internal/middleware"
	"github.com/dnwandana/go-api-template/internal/repositories/postgres"
	"github.com/dnwandana/go-api-template/internal/routes"
)

// entry point of the application
func main() {
	// initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// load configuration
	cfg := config.Load()

	// connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// initialize repositories
	userRepo := postgres.NewUserRepository(db)
	todoRepo := postgres.NewTodoRepository(db)

	// initialize controllers
	authController := controllers.NewAuthController(userRepo, cfg)
	todoController := controllers.NewTodoController(todoRepo, cfg)

	// set up router
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux, cfg, authController, todoController)

	// chain middlewares: Logger -> CORS -> Mux
	handler := middleware.RequestLogger(logger)(middleware.CORS(cfg.AllowedOrigins)(mux))

	// server configuration
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	// start server in a goroutine
	go func() {
		logger.Info("Server is starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Server is shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server exited properly")
}
