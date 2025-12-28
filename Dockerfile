# Build stage for Go binary
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum* ./
RUN go mod download || true

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o preview ./cmd/preview

# Final stage
FROM php:8.2-fpm-alpine

# Install system dependencies
RUN apk add --no-cache \
    nginx \
    mysql \
    mysql-client \
    nodejs \
    npm \
    composer \
    supervisor \
    curl \
    git \
    zip \
    unzip \
    libpng-dev \
    libjpeg-turbo-dev \
    freetype-dev \
    libzip-dev \
    oniguruma-dev

# Install PHP extensions
RUN docker-php-ext-configure gd --with-freetype --with-jpeg \
    && docker-php-ext-install \
    pdo_mysql \
    mbstring \
    exif \
    pcntl \
    bcmath \
    gd \
    zip

# Install cloudflared
RUN curl -L https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64 -o /usr/local/bin/cloudflared \
    && chmod +x /usr/local/bin/cloudflared

# Setup MySQL data directory
RUN mkdir -p /var/lib/mysql /run/mysqld \
    && chown -R mysql:mysql /var/lib/mysql /run/mysqld \
    && mysql_install_db --user=mysql --datadir=/var/lib/mysql

# Setup Nginx
RUN mkdir -p /run/nginx /var/log/nginx

# Copy Go binary from builder
COPY --from=builder /build/preview /usr/local/bin/preview

# Set working directory
WORKDIR /app

# Default environment variables
ENV HOURS=2 \
    DB_DATABASE=laravel \
    DB_USERNAME=laravel \
    DB_PASSWORD=secret \
    APP_PATH=/app \
    PORT=80

# Expose port
EXPOSE 80

# Entry point
ENTRYPOINT ["preview"]
