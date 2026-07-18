package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/database"
	"github.com/workshopin/backend/internal/routes"
	"github.com/workshopin/backend/pkg/logger"
)

// @title Workshopin Backend API
// @version 1.0
// @description Backend API for Workshopin — a community event registration and payment platform.
// @description Handles event registration, participant management, payment processing, settlement tracking, and organizer onboarding.
// @termsOfService http://swagger.io/terms/

// @contact.name Workshopin API Support
// @contact.url https://workshopin.com/support
// @contact.email dev@workshopin.com

// @license.name Proprietary
// @license.url https://workshopin.com/license

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @externalDocs.description OpenAPI
// @externalDocs.url https://swagger.io/resources/open-api/

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	log := logger.New(cfg.App.Env)
	defer logger.Sync()

	// Connect to database
	db := database.New(&cfg.Database)
	_ = db // will be used by router and repositories later

	// Set up router
	router := routes.SetupRouter(cfg, db)

	// Build server address
	addr := fmt.Sprintf(":%d", cfg.App.Port)

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Infof("starting server on %s [%s]", addr, cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Info("server exited gracefully")
}
