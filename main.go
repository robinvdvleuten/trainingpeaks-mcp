package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"github.com/robinvdvleuten/trainingpeaks-mcp/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/oauth"
	"github.com/robinvdvleuten/trainingpeaks-mcp/server"
	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
)

var cli struct {
	Host string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
	Port int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
}

// ChatGPT's fixed redirect URIs for OAuth.
var chatGPTRedirectURIs = []string{
	"https://chatgpt.com/aip/g/g-a-callback/oauth/callback",
	"https://platform.openai.com/apps-manage/oauth",
}

func main() {
	kong.Parse(&cli,
		kong.Name("trainingpeaks-mcp"),
		kong.Description("MCP server for TrainingPeaks fitness data"),
	)

	// Logger can now use stdout (no JSON-RPC conflict with HTTP transport)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	username := os.Getenv("TP_USERNAME")
	password := os.Getenv("TP_PASSWORD")
	clientID := os.Getenv("OAUTH_CLIENT_ID")
	appURL := os.Getenv("APP_URL")

	if username == "" || password == "" || clientID == "" {
		logger.Error("missing required environment variables", "required", "TP_USERNAME, TP_PASSWORD, OAUTH_CLIENT_ID")
		os.Exit(1)
	}

	// Create token store for persistence (caches tokens across restarts)
	tokenStore := session.NewFileTokenStore("")

	// Create token source for authentication (uses oauth2.ReuseTokenSource for caching)
	tokenSource := session.NewTokenSource(
		session.Credentials{Username: username, Password: password},
		session.WithHeadless(true),
		session.WithLogger(logger),
		session.WithTokenStore(tokenStore),
	)

	// Warm token cache and validate credentials at startup
	if _, err := tokenSource.Token(); err != nil {
		logger.Error("authentication failed", "error", err)
		os.Exit(1)
	}

	// Create API client
	client, err := api.NewClient(
		api.WithTokenSource(tokenSource),
		api.WithLogger(logger),
	)
	if err != nil {
		logger.Error("failed to create API client", "error", err)
		os.Exit(1)
	}

	// Create MCP server with all tools
	mcpServer := mcp.NewServer(client, mcp.WithLogger(logger))

	// Generate RSA key for JWT signing
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		logger.Error("failed to generate signing key", "error", err)
		os.Exit(1)
	}

	// Server address
	addr := net.JoinHostPort(cli.Host, strconv.Itoa(cli.Port))

	// Application URL (must match how server is accessed externally)
	// Set APPLICATION_URL for production (e.g., https://your-domain.com)
	if appURL == "" {
		appURL = fmt.Sprintf("http://%s", addr)
	}

	// Create OIDC provider with pre-registered ChatGPT client (PKCE-only, no secret)
	oidcProvider, err := oauth.NewProvider(appURL, privateKey,
		oauth.WithStaticClient(clientID, chatGPTRedirectURIs),
	)
	if err != nil {
		logger.Error("failed to create OIDC provider", "error", err)
		os.Exit(1)
	}

	logger.Debug("OAuth client registered", "client_id", clientID)

	// Create HTTP server with MCP + OIDC endpoints
	srv := server.NewServer(mcpServer, &tokenValidatorAdapter{oidcProvider}, oidcProvider.Handler(),
		server.WithAddr(addr),
		server.WithLogger(logger),
		server.WithAppURL(appURL),
	)

	// Start server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("MCP server started", "addr", addr, "endpoint", "/mcp", "auth", "enabled")

	// Wait for shutdown signal
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	// Graceful shutdown with fallback to force-close
	logger.Info("shutting down...")

	// Short timeout - SSE connections won't close gracefully anyway
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		// Timeout expected with active SSE connections - force close
		logger.Debug("graceful shutdown timed out, forcing close", "error", err)
		srv.Close()
	}
	logger.Info("MCP server stopped")
}

// tokenValidatorAdapter adapts oauth.Provider to server.TokenValidator interface.
type tokenValidatorAdapter struct {
	provider *oauth.Provider
}

func (a *tokenValidatorAdapter) ValidateToken(ctx context.Context, token string) (*server.TokenInfo, error) {
	info, err := a.provider.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return &server.TokenInfo{
		Subject:    info.Subject,
		Expiration: info.Expiration,
		Scopes:     info.Scopes,
	}, nil
}
