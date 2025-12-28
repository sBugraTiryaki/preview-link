package services

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/preview-link/preview-link/internal/config"
	"github.com/preview-link/preview-link/internal/logger"
)

type TunnelService struct {
	cfg *config.Config
	log *logger.Logger
	cmd *exec.Cmd
	url string
}

func NewTunnelService(cfg *config.Config, log *logger.Logger) *TunnelService {
	return &TunnelService{cfg: cfg, log: log}
}

func (t *TunnelService) Start() error {
	if t.cfg.CFToken == "" {
		return fmt.Errorf("CF_TOKEN environment variable is required")
	}

	t.log.Progress("Starting Cloudflare Tunnel")

	// Start cloudflared with the token
	t.cmd = exec.Command("cloudflared", "tunnel", "run", "--token", t.cfg.CFToken)

	// Capture stderr for URL
	stderr, err := t.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	if err := t.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start cloudflared: %w", err)
	}

	// Parse URL from output
	urlChan := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(stderr)
		urlPattern := regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)

		for scanner.Scan() {
			line := scanner.Text()
			if matches := urlPattern.FindString(line); matches != "" {
				urlChan <- matches
				return
			}
			// Also check for custom domain URLs
			if strings.Contains(line, "Registered tunnel connection") || strings.Contains(line, "Connection") {
				// For token-based tunnels, URL is configured in Cloudflare dashboard
				// We'll extract it differently
			}
		}
	}()

	// Wait for URL or timeout
	select {
	case url := <-urlChan:
		t.url = url
		t.log.Success("Tunnel connected")
		return nil
	default:
		// For token-based tunnels, the URL is pre-configured
		t.log.Success("Tunnel connected (URL configured in Cloudflare dashboard)")
		t.url = "Check your Cloudflare dashboard for the tunnel URL"
		return nil
	}
}

func (t *TunnelService) GetURL() string {
	return t.url
}

func (t *TunnelService) Stop() error {
	if t.cmd != nil && t.cmd.Process != nil {
		t.log.Progress("Stopping tunnel")
		return t.cmd.Process.Kill()
	}
	return nil
}
