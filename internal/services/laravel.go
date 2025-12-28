package services

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/preview-link/preview-link/internal/config"
	"github.com/preview-link/preview-link/internal/logger"
)

type LaravelService struct {
	cfg *config.Config
	log *logger.Logger
}

func NewLaravelService(cfg *config.Config, log *logger.Logger) *LaravelService {
	return &LaravelService{cfg: cfg, log: log}
}

func (l *LaravelService) Setup() error {
	// Check if Laravel project exists
	if !l.isLaravelProject() {
		return fmt.Errorf("no Laravel project found in %s", l.cfg.AppPath)
	}

	// Setup .env file
	if err := l.setupEnv(); err != nil {
		return err
	}

	// Run composer install if vendor doesn't exist
	if err := l.composerInstall(); err != nil {
		return err
	}

	// Run migrations
	if err := l.migrate(); err != nil {
		return err
	}

	// Run seeders
	if err := l.seed(); err != nil {
		return err
	}

	// Build assets
	if err := l.buildAssets(); err != nil {
		return err
	}

	return nil
}

func (l *LaravelService) isLaravelProject() bool {
	artisanPath := filepath.Join(l.cfg.AppPath, "artisan")
	_, err := os.Stat(artisanPath)
	return err == nil
}

func (l *LaravelService) setupEnv() error {
	l.log.Progress("Setting up .env file")

	envPath := filepath.Join(l.cfg.AppPath, ".env")
	envExamplePath := filepath.Join(l.cfg.AppPath, ".env.example")

	// If .env doesn't exist, copy from .env.example
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		if _, err := os.Stat(envExamplePath); err == nil {
			input, err := os.ReadFile(envExamplePath)
			if err != nil {
				return fmt.Errorf("failed to read .env.example: %w", err)
			}
			if err := os.WriteFile(envPath, input, 0644); err != nil {
				return fmt.Errorf("failed to create .env: %w", err)
			}
		}
	}

	// Read current .env
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		return fmt.Errorf("failed to read .env: %w", err)
	}

	env := string(envContent)

	// Update database settings
	env = l.updateEnvValue(env, "DB_CONNECTION", "mysql")
	env = l.updateEnvValue(env, "DB_HOST", "127.0.0.1")
	env = l.updateEnvValue(env, "DB_PORT", "3306")
	env = l.updateEnvValue(env, "DB_DATABASE", l.cfg.DBDatabase)
	env = l.updateEnvValue(env, "DB_USERNAME", l.cfg.DBUsername)
	env = l.updateEnvValue(env, "DB_PASSWORD", l.cfg.DBPassword)

	// Generate APP_KEY if not set
	if l.cfg.AppKey == "" && !strings.Contains(env, "APP_KEY=base64:") {
		appKey, err := l.generateAppKey()
		if err != nil {
			return fmt.Errorf("failed to generate APP_KEY: %w", err)
		}
		env = l.updateEnvValue(env, "APP_KEY", appKey)
	} else if l.cfg.AppKey != "" {
		env = l.updateEnvValue(env, "APP_KEY", l.cfg.AppKey)
	}

	// Write updated .env
	if err := os.WriteFile(envPath, []byte(env), 0644); err != nil {
		return fmt.Errorf("failed to write .env: %w", err)
	}

	l.log.Success(".env configured")
	return nil
}

func (l *LaravelService) updateEnvValue(env, key, value string) string {
	lines := strings.Split(env, "\n")
	found := false

	for i, line := range lines {
		if strings.HasPrefix(line, key+"=") {
			lines[i] = fmt.Sprintf("%s=%s", key, value)
			found = true
			break
		}
	}

	if !found {
		lines = append(lines, fmt.Sprintf("%s=%s", key, value))
	}

	return strings.Join(lines, "\n")
}

func (l *LaravelService) generateAppKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}
	return "base64:" + base64.StdEncoding.EncodeToString(key), nil
}

func (l *LaravelService) composerInstall() error {
	vendorPath := filepath.Join(l.cfg.AppPath, "vendor")
	if _, err := os.Stat(vendorPath); err == nil {
		l.log.Success("Vendor directory exists, skipping composer install")
		return nil
	}

	l.log.Progress("Running composer install")

	cmd := exec.Command("composer", "install", "--no-interaction", "--no-dev", "--optimize-autoloader")
	cmd.Dir = l.cfg.AppPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("composer install failed: %w", err)
	}

	l.log.Success("Composer dependencies installed")
	return nil
}

func (l *LaravelService) migrate() error {
	l.log.Progress("Running migrations")

	cmd := exec.Command("php", "artisan", "migrate", "--force")
	cmd.Dir = l.cfg.AppPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	l.log.Success("Migrations completed")
	return nil
}

func (l *LaravelService) seed() error {
	l.log.Progress("Running database seeders")

	cmd := exec.Command("php", "artisan", "db:seed", "--force")
	cmd.Dir = l.cfg.AppPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// Seeding is optional, just warn
		l.log.Warning("Seeding skipped (no seeders or failed)")
		return nil
	}

	l.log.Success("Database seeded")
	return nil
}

func (l *LaravelService) buildAssets() error {
	packageJsonPath := filepath.Join(l.cfg.AppPath, "package.json")
	if _, err := os.Stat(packageJsonPath); os.IsNotExist(err) {
		l.log.Warning("No package.json found, skipping asset build")
		return nil
	}

	nodeModulesPath := filepath.Join(l.cfg.AppPath, "node_modules")
	if _, err := os.Stat(nodeModulesPath); os.IsNotExist(err) {
		l.log.Progress("Running npm install")

		cmd := exec.Command("npm", "install")
		cmd.Dir = l.cfg.AppPath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("npm install failed: %w", err)
		}
	}

	l.log.Progress("Building assets (npm run build)")

	cmd := exec.Command("npm", "run", "build")
	cmd.Dir = l.cfg.AppPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		l.log.Warning("Asset build failed, continuing anyway")
		return nil
	}

	l.log.Success("Assets built")
	return nil
}
