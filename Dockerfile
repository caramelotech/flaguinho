# Dashboard build stage
FROM --platform=$BUILDPLATFORM node:26-alpine AS web

WORKDIR /build

COPY web/package.json web/package-lock.json ./web/
RUN npm --prefix web ci

# The dashboard imports the colors, logo and favicon from the site
COPY site/assets ./site/assets
COPY web ./web
RUN npm --prefix web run build

# Build stage
FROM golang:1.27.5-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
COPY sdk/go.mod ./sdk/
RUN go mod download

# Copy source code
COPY . .
COPY --from=web /build/internal/dashboard/dist ./internal/dashboard/dist

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o server ./cmd/flaguinho

# Runtime stage
FROM alpine:3.25

WORKDIR /app

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# Copy binary from builder
COPY --from=builder /build/server .

# Create necessary directories and set permissions
RUN mkdir -p /app/data && \
    chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT:-3000}/ping || exit 1

# Run the application
CMD ["./server"]
