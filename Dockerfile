# ===== Builder =====
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git curl ca-certificates bash

# Install just
RUN curl -fsSL https://just.systems/install.sh | bash -s -- --to /usr/local/bin

# Install migrate CLI
RUN go install -tags 'pgx5' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/seed ./cmd/seed

# ===== Final image =====
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

# Copy tools + binaries
COPY --from=builder /usr/local/bin/just /usr/local/bin/just
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY --from=builder /bin/api /usr/local/bin/api
COPY --from=builder /bin/seed /usr/local/bin/seed

WORKDIR /app

# Copy justfile + migrations
COPY .justfile .
COPY cmd/migrate/migrations ./cmd/migrate/migrations

# Entrypoint
COPY <<'EOF' /entrypoint.sh
#!/bin/sh
set -e

echo "==> waiting for database..."
until output=$(just migrate-up 2>&1); do
  echo "Migration failed: $output"
  echo "Retrying in 2s..."
  sleep 2
done


echo "==> database is ready, running migrations"
just migrate-up

echo "==> seeding database"
just seed || true

echo "==> starting API"
exec /usr/local/bin/api
EOF

RUN chmod +x /entrypoint.sh

EXPOSE 8080
ENTRYPOINT ["/entrypoint.sh"]