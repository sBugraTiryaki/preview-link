package services

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/preview-link/preview-link/internal/config"
	"github.com/preview-link/preview-link/internal/logger"
)

type NginxService struct {
	cfg *config.Config
	log *logger.Logger
}

func NewNginxService(cfg *config.Config, log *logger.Logger) *NginxService {
	return &NginxService{cfg: cfg, log: log}
}

func (n *NginxService) Start() error {
	// Write nginx config
	if err := n.writeConfig(); err != nil {
		return err
	}

	// Start PHP-FPM
	n.log.Progress("Starting PHP-FPM")
	phpFpm := exec.Command("php-fpm", "-D")
	if err := phpFpm.Run(); err != nil {
		return fmt.Errorf("failed to start PHP-FPM: %w", err)
	}
	n.log.Success("PHP-FPM started")

	// Start Nginx
	n.log.Progress("Starting Nginx")
	nginx := exec.Command("nginx")
	if err := nginx.Run(); err != nil {
		return fmt.Errorf("failed to start Nginx: %w", err)
	}
	n.log.Success("Nginx started")

	return nil
}

func (n *NginxService) writeConfig() error {
	n.log.Progress("Configuring Nginx")

	publicPath := filepath.Join(n.cfg.AppPath, "public")

	config := fmt.Sprintf(`
worker_processes auto;
pid /run/nginx.pid;
error_log /var/log/nginx/error.log;

events {
    worker_connections 1024;
}

http {
    include /etc/nginx/mime.types;
    default_type application/octet-stream;

    sendfile on;
    keepalive_timeout 65;

    access_log /var/log/nginx/access.log;

    server {
        listen %d default_server;
        server_name _;

        root %s;
        index index.php index.html;

        # Laravel routing
        location / {
            try_files $uri $uri/ /index.php?$query_string;
        }

        # PHP processing
        location ~ \.php$ {
            fastcgi_pass 127.0.0.1:9000;
            fastcgi_param SCRIPT_FILENAME $realpath_root$fastcgi_script_name;
            include fastcgi_params;
            fastcgi_hide_header X-Powered-By;
        }

        # Deny access to hidden files
        location ~ /\. {
            deny all;
        }

        # Cache static assets
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }
}
`, n.cfg.Port, publicPath)

	configPath := "/etc/nginx/nginx.conf"
	if err := os.WriteFile(configPath, []byte(config), 0644); err != nil {
		return fmt.Errorf("failed to write nginx config: %w", err)
	}

	n.log.Success("Nginx configured")
	return nil
}

func (n *NginxService) Stop() error {
	n.log.Progress("Stopping Nginx")
	exec.Command("nginx", "-s", "quit").Run()
	exec.Command("pkill", "php-fpm").Run()
	return nil
}
