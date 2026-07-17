package main

import (
	"context"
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
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	mcpserver "github.com/robinvdvleuten/trainingpeaks-mcp/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/oauth"
	"github.com/robinvdvleuten/trainingpeaks-mcp/server"
	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
)

var cli struct {
	LogLevel    string `default:"info" env:"LOG_LEVEL" help:"Log level (debug, info, warn, error)." short:"l"`
	SessionFile string `default:".session.json" env:"SESSION_FILE" help:"Path to the TrainingPeaks API token cache file." short:"s"`
	SessionDir  string `default:".sessions" env:"SESSION_DIR" help:"Directory where the /mcp endpoint caches per-credential TrainingPeaks tokens."`
	OAuthFile   string `default:".oauth.json" env:"OAUTH_FILE" help:"Path to the OAuth grant session cache file."`
	ChromePath  string `env:"CHROME_PATH" help:"Path to Chrome executable for browser automation."`

	Stdio struct{} `cmd:"" default:"1" help:"Serve via stdin/stdout (default for Claude Desktop, Cursor, etc.)"`

	SSE struct {
		Host   string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
		Port   int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
		AppURL string `env:"APP_URL" help:"Public URL of the application (for OAuth issuer). Defaults to http://HOST:PORT" short:"a"`
	} `cmd:"" help:"Serve via SSE endpoint (for ChatGPT integration)."`
}

// Fixed redirect URIs allowed for OAuth (ChatGPT and Claude).
var allowedRedirectURIs = []string{
	"https://chatgpt.com/connector/oauth/krtOw8i2YDmG",
	"https://claude.ai/api/mcp/auth_callback",
}

// newLogger creates a logger with the specified level.
func newLogger(level string) (*slog.Logger, error) {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		return nil, fmt.Errorf("invalid log level %q, must be one of: debug, info, warn, error", level)
	}

	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})), nil
}

func main() {
	ctx := kong.Parse(&cli,
		kong.Name("trainingpeaks-mcp"),
		kong.Description("MCP server for TrainingPeaks fitness data"),
	)

	logger, err := newLogger(cli.LogLevel)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Initialize shared resources (auth, API client, MCP server). Authentication
	// is not performed here; warmup triggers it explicitly.
	mcpServer, warmup, err := initializeMCPServer(logger, cli.SessionFile, cli.ChromePath)
	if err != nil {
		logger.Error("initialization failed", "error", err)
		os.Exit(1)
	}

	// Route to appropriate transport handler
	switch ctx.Command() {
	case "stdio", "":
		// Default: stdio transport (Claude Desktop, Cursor, etc.). No listener to
		// unblock, so validate credentials up front.
		if err := warmup(); err != nil {
			logger.Error("authentication failed", "error", err)
			os.Exit(1)
		}
		if err := runStdio(mcpServer, logger); err != nil {
			logger.Error("stdio server error", "error", err)
			os.Exit(1)
		}

	case "sse":
		// HTTP transport. Bind the listener immediately; warm the TrainingPeaks
		// token in the background so a slow (or browser-based) login never blocks
		// incoming MCP handshakes. Transient failures retry with backoff; all
		// failures are logged, not fatal — per-request lazy auth retries
		// naturally on the first tool call.
		go func() {
			backoff := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 5 * time.Minute}
			for attempt := 0; ; attempt++ {
				err := warmup()
				if err == nil {
					return
				}
				if errors.Is(err, session.ErrInvalidCredentials) {
					logger.Error("TrainingPeaks rejected TP_USERNAME/TP_PASSWORD; fix credentials and redeploy", "error", err)
					return
				}
				if attempt >= len(backoff) {
					logger.Warn("token warmup giving up; will authenticate lazily on first tool call", "error", err)
					return
				}
				logger.Warn("token warmup failed; retrying", "attempt", attempt+1, "retry_in", backoff[attempt], "error", err)
				time.Sleep(backoff[attempt])
			}
		}()
		if err := runSSE(mcpServer, cli.SSE.Host, cli.SSE.Port, cli.SSE.AppURL, cli.OAuthFile, logger); err != nil {
			logger.Error("sse server error", "error", err)
			os.Exit(1)
		}
	}
}

// initializeMCPServer creates the MCP server with all shared resources. It does
// not authenticate; the returned warmup function performs (and caches) the
// initial TrainingPeaks login when called.
func initializeMCPServer(logger *slog.Logger, sessionFile string, chromePath string) (*mcp.Server, func() error, error) {
	username := os.Getenv("TP_USERNAME")
	password := os.Getenv("TP_PASSWORD")

	if username == "" || password == "" {
		return nil, nil, errors.New("missing required environment variables: TP_USERNAME, TP_PASSWORD")
	}

	// Create token store for persistence (caches tokens across restarts)
	tokenStore := session.NewFileTokenStore(sessionFile)

	// Create token source for authentication (uses oauth2.ReuseTokenSource for caching)
	tokenSource := session.NewTokenSource(
		session.Credentials{Username: username, Password: password},
		session.WithHeadless(true),
		session.WithLogger(logger),
		session.WithTokenStore(tokenStore),
		session.WithChromePath(chromePath),
	)

	warmup := func() error {
		if _, err := tokenSource.Token(); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}
		return nil
	}

	// Create API client
	client, err := api.NewClient(
		api.WithTokenSource(tokenSource),
		api.WithLogger(logger),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create API client: %w", err)
	}

	// Create MCP server with all tools
	return mcpserver.NewServer(client, mcpserver.WithLogger(logger.With("component", "mcp"))), warmup, nil
}

// runStdio serves the MCP protocol via stdin/stdout.
func runStdio(mcpServer *mcp.Server, logger *slog.Logger) error {
	logger.Info("MCP server started", "transport", "stdio")

	// Create stdio handler
	stdioHandler := mcpserver.NewStdioHandler(mcpServer)

	// Run server on stdin/stdout
	return stdioHandler.Run(context.Background())
}

// runSSE serves the MCP protocol via Server-Sent Events (HTTP).
func runSSE(mcpServer *mcp.Server, host string, port int, appURL string, oauthFile string, logger *slog.Logger) error {
	clientID := os.Getenv("OAUTH_CLIENT_ID")
	if clientID == "" {
		return errors.New("missing required environment variable: OAUTH_CLIENT_ID")
	}

	keyPEM := os.Getenv("OAUTH_PRIVATE_KEY")
	if keyPEM == "" {
		return errors.New("missing required environment variable: OAUTH_PRIVATE_KEY")
	}
	privateKey, err := oauth.ParseRSAPrivateKeyPEM([]byte(keyPEM))
	if err != nil {
		return fmt.Errorf("load OAuth private key: %w", err)
	}

	// Server address
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	// Application URL (must match how server is accessed externally)
	if appURL == "" {
		appURL = fmt.Sprintf("http://%s", addr)
	}

	oauthStore, err := oauth.NewFileOAuthStore(oauthFile)
	if err != nil {
		return fmt.Errorf("load OAuth session store: %w", err)
	}

	// Create OIDC provider with pre-registered ChatGPT client (PKCE-only, no secret)
	oidcProvider, err := oauth.NewProvider(appURL, privateKey,
		oauth.WithStaticClient(clientID, allowedRedirectURIs, []string{"openid", "offline_access"}),
		oauth.WithAuthnSessionStore(oauthStore.AuthnSessionStore()),
		oauth.WithGrantSessionStore(oauthStore.GrantSessionStore()),
	)
	if err != nil {
		return fmt.Errorf("failed to create OIDC provider: %w", err)
	}

	logger.Debug("OAuth client registered", "client_id", clientID)

	// Create HTTP server with MCP + OIDC endpoints
	srv := server.NewServer(mcpServer, oidcProvider, oidcProvider.Handler(server.OIDCLoggingMiddleware(logger)),
		server.WithAddr(addr),
		server.WithLogger(logger),
		server.WithAppURL(appURL),
		server.WithChromePath(cli.ChromePath),
		server.WithSessionDir(cli.SessionDir),
	)

	// Start server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("MCP server started", "transport", "sse", "addr", addr, "endpoint", "/sse", "auth", "enabled")

	// Wait for shutdown signal
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdownCtx.Done()

	// Graceful shutdown with fallback to force-close
	logger.Info("shutting down...")

	// Short timeout - SSE connections won't close gracefully anyway
	timeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(timeout); err != nil {
		// Timeout expected with active SSE connections - force close
		logger.Debug("graceful shutdown timed out, forcing close", "error", err)
		srv.Close()
	}
	logger.Info("MCP server stopped")

	return nil
}
