# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Build the Go binary
# ==============================================================================
FROM golang:1.27-bookworm AS builder

WORKDIR /src

# Copy dependency files first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /trainingpeaks-mcp .

# ==============================================================================
# Stage 2: Runtime with headless Chrome
# ==============================================================================
FROM chromedp/headless-shell:stable

# Chrome binary path (picked up by CLI via env:"CHROME_PATH")
ENV CHROME_PATH=/headless-shell/headless-shell \
    HOST=0.0.0.0

# Install tini for proper signal handling + additional system packages
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tini \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy binary from builder
COPY --from=builder /trainingpeaks-mcp .

# Expose default port
EXPOSE 8080

# Use tini as init to handle signals and reap zombies
ENTRYPOINT ["/usr/bin/tini", "-s", "--"]

# Run the HTTP/SSE server
CMD ["./trainingpeaks-mcp", "sse"]
