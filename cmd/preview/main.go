package main

import (
	"fmt"
	"os"

	"github.com/preview-link/preview-link/internal/config"
	"github.com/preview-link/preview-link/internal/logger"
	"github.com/preview-link/preview-link/internal/services"
	"github.com/preview-link/preview-link/internal/timer"
)

func main() {
	log := logger.New()
	log.Banner()

	// Load configuration
	cfg := config.Load()

	// Validate required config
	if cfg.CFToken == "" {
		log.Error("CF_TOKEN environment variable is required")
		log.Info("Get your token from: https://dash.cloudflare.com -> Zero Trust -> Access -> Tunnels")
		os.Exit(1)
	}

	// Initialize services
	mysql := services.NewMySQLService(cfg, log)
	laravel := services.NewLaravelService(cfg, log)
	nginx := services.NewNginxService(cfg, log)
	tunnel := services.NewTunnelService(cfg, log)

	// Shutdown function
	shutdown := func() {
		tunnel.Stop()
		nginx.Stop()
		mysql.Stop()
	}

	// Step 1: Start MySQL
	log.Step(1, 5, "Starting MySQL")
	if err := mysql.Start(); err != nil {
		log.Error(fmt.Sprintf("MySQL failed: %v", err))
		os.Exit(1)
	}

	// Step 2: Setup Laravel
	log.Step(2, 5, "Setting up Laravel")
	if err := laravel.Setup(); err != nil {
		log.Error(fmt.Sprintf("Laravel setup failed: %v", err))
		shutdown()
		os.Exit(1)
	}

	// Step 3: Start Nginx + PHP-FPM
	log.Step(3, 5, "Starting web server")
	if err := nginx.Start(); err != nil {
		log.Error(fmt.Sprintf("Nginx failed: %v", err))
		shutdown()
		os.Exit(1)
	}

	// Step 4: Start tunnel
	log.Step(4, 5, "Connecting tunnel")
	if err := tunnel.Start(); err != nil {
		log.Error(fmt.Sprintf("Tunnel failed: %v", err))
		shutdown()
		os.Exit(1)
	}

	// Step 5: Display URL
	log.Step(5, 5, "Preview ready!")
	log.URL(tunnel.GetURL())

	// Start timer
	log.Info(fmt.Sprintf("Preview will expire in %d hours", cfg.Hours))
	t := timer.New(cfg.Hours, log, shutdown)
	t.Start()
}
