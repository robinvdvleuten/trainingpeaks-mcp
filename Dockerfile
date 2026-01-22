# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Build the Go binary
# ==============================================================================
FROM golang:1.24-bookworm AS builder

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

# Chrome DevTools URL for connecting to the headless-shell Chrome instance
ENV CHROME_DEVTOOLS_URL=ws://localhost:9222 \
    HOST=0.0.0.0

# Install tini for proper signal handling and wget for health checks
RUN apt-get update && apt-get install -y --no-install-recommends \
    tini \
    wget \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy binary and entrypoint script
COPY --from=builder /trainingpeaks-mcp .

# Expose default port
EXPOSE 8080

# Use tini as init to handle signals and reap zombies
ENTRYPOINT ["/usr/bin/tini", "-s", "--"]

# Copy custom entrypoint script
COPY docker/entrypoint.sh .
RUN chmod +x entrypoint.sh

# Start Chrome and the application via entrypoint script
CMD ["./entrypoint.sh"]
