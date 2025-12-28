# Preview-Link

Instant preview URLs for Laravel projects. Share your work-in-progress with clients without deploying.

## Features

- Single command setup
- Full-stack preview (Laravel + MySQL)
- Automatic HTTPS via Cloudflare Tunnel
- Auto-shutdown after specified time
- Zero configuration for standard Laravel projects

## Quick Start

```bash
docker run -d \
  -v $(pwd):/app \
  -e CF_TOKEN=your_cloudflare_tunnel_token \
  -e HOURS=2 \
  ghcr.io/preview-link/preview-link
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| CF_TOKEN | Yes | - | Cloudflare Tunnel token |
| HOURS | No | 2 | Preview duration in hours |
| DB_DATABASE | No | laravel | Database name |
| DB_USERNAME | No | laravel | Database username |
| DB_PASSWORD | No | secret | Database password |

## Getting a Cloudflare Tunnel Token

1. Go to [Cloudflare Dashboard](https://dash.cloudflare.com)
2. Navigate to Zero Trust → Access → Tunnels
3. Create a new tunnel
4. Copy the token

## What happens when you run it?

1. MySQL starts and creates the database
2. Laravel `.env` is configured automatically
3. `composer install` runs (if vendor/ missing)
4. `php artisan migrate --force` runs
5. `php artisan db:seed --force` runs
6. `npm install && npm run build` runs
7. PHP-FPM + Nginx start
8. Cloudflare Tunnel connects
9. You get a public HTTPS URL!

## Requirements

- Docker
- A Laravel project with standard structure
- Cloudflare account (free)

## License

MIT
