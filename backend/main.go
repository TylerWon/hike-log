package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TylerWon/hike-log/backend/src/auth"
	"github.com/TylerWon/hike-log/backend/src/config"
	"github.com/TylerWon/hike-log/backend/src/database"
	"github.com/TylerWon/hike-log/backend/src/handler"
	"github.com/TylerWon/hike-log/backend/src/logging"
	"github.com/TylerWon/hike-log/backend/src/metrics"
	"github.com/TylerWon/hike-log/backend/src/middleware"
	"github.com/TylerWon/hike-log/backend/src/photostorage"
	"github.com/TylerWon/hike-log/backend/src/router"
	"github.com/TylerWon/hike-log/backend/src/s3client"
	"github.com/TylerWon/hike-log/backend/src/store"
	"github.com/gin-gonic/gin"
)

const (
	appPort         = ":8080"
	metricsPort     = ":9090"
	shutdownTimeout = 15 * time.Second
)

func main() {
	slog.SetDefault(slog.New(logging.NewCustomLogHandler(slog.NewJSONHandler(os.Stdout, nil))))

	cfg, err := config.New()
	if err != nil {
		fatal("Failed to load config", err)
	}

	if cfg.Env != "local" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		fatal("Failed to connect to database", err)
	}

	store, err := store.New(db)
	if err != nil {
		fatal("Failed to create store", err)
	}

	s3Client, err := s3client.New(cfg.Env, cfg.AWS)
	if err != nil {
		fatal("Failed to setup S3 client", err)
	}

	photoStorage, err := photostorage.New(s3Client, cfg.AWS.S3.BucketPublicURL)
	if err != nil {
		fatal("Failed to setup photo storage", err)
	}

	auth, err := auth.New(cfg.Auth)
	if err != nil {
		fatal("Failed to setup auth", err)
	}

	handler, err := handler.NewHandler(db, store, photoStorage, auth)
	if err != nil {
		fatal("Failed to setup handler", err)
	}

	metrics := metrics.New()

	middleware, err := middleware.New(auth, metrics, cfg.FrontendURL)
	if err != nil {
		fatal("Failed to setup middleware", err)
	}

	appRouter, err := router.New(handler, middleware)
	if err != nil {
		fatal("Failed to setup router", err)
	}
	appServer := &http.Server{
		Addr:    appPort,
		Handler: appRouter,
	}

	metricsRouter := metrics.CreateRouter()
	metricsServer := &http.Server{
		Addr:    metricsPort,
		Handler: metricsRouter,
	}

	go runServer(appServer)
	go runServer(metricsServer)

	gracefulShutdown(appServer, metricsServer, db)
}

// Starts the given HTTP server.
func runServer(server *http.Server) {
	// Blocks until error or shutdown
	err := server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		fatal("Server error", err)
	}
}

// Handles shutdown of the application.
func gracefulShutdown(server *http.Server, metricsServer *http.Server, db database.Database) {
	// Wait for termination signals (SIGTERM, SIGINT)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		slog.Error("App server shutdown error", "err", err)
	}

	err = metricsServer.Shutdown(ctx)
	if err != nil {
		slog.Error("Metrics server shutdown error", "err", err)
	}

	// Close connection to database
	err = db.Close()
	if err != nil {
		slog.Error("Failed to close database connection", "err", err)
	}
}

// Logs a message then terminates the application.
func fatal(msg string, err error) {
	slog.Error(msg, "err", err)
	os.Exit(1)
}
