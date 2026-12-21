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
	"path/filepath"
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
	"golang.org/x/oauth2"
)

var cli struct {
	LogLevel    string `default:"info" enum:"debug,info,warn,error" env:"LOG_LEVEL" help:"Log level (debug, info, warn, error)." short:"l"`
	SessionFile string `default:".session.json" env:"SESSION_FILE" help:"Path to the TrainingPeaks API token cache file." short:"s"`
	SessionDir  string `default:".sessions" env:"SESSION_DIR" help:"Directory where the /mcp endpoint caches per-credential TrainingPeaks tokens."`
	OAuthFile   string `default:".oauth.json" env:"OAUTH_FILE" help:"Path to the OAuth grant session cache file."`
	ChromePath  string `env:"CHROME_PATH" help:"Path to Chrome executable for browser automation."`
	ReadOnly    bool   `env:"READ_ONLY" help:"Remove all tools that can change TrainingPeaks data."`

	Stdio struct{} `cmd:"" default:"1" help:"Serve via stdin/stdout (default for Claude Desktop, Cursor, etc.)"`

	SSE struct {
		Host   string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
		Port   int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
		AppURL string `env:"APP_URL" help:"Public URL of the application (for OAuth issuer). Defaults to http://HOST:PORT" short:"a"`
	} `cmd:"" help:"Serve via SSE endpoint (for ChatGPT integration)."`
}

func main() {
	ctx := kong.Parse(&cli,
		kong.Name("trainingpeaks-mcp"),
		kong.Description("MCP server for TrainingPeaks fitness data"),
	)

	var level slog.Level
	if err := level.UnmarshalText([]byte(cli.LogLevel)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	var err error
	switch ctx.Command() {
	case "stdio", "":
		err = runStdio(logger)
	case "sse":
		err = runSSE(logger)
	}
	if err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

// newTrainingPeaksServer builds the MCP server for one TrainingPeaks account.
// It does not log in; the first use of the returned token source does.
func newTrainingPeaksServer(creds session.Credentials, tokenPath string, logger *slog.Logger) (*mcp.Server, oauth2.TokenSource) {
	ts := session.NewTokenSource(creds, tokenPath,
		session.WithLogger(logger),
		session.WithChromePath(cli.ChromePath),
	)
	client := api.NewClient(ts, api.WithLogger(logger))
	return mcpserver.NewServer(client,
		mcpserver.WithLogger(logger.With("component", "mcp")),
		mcpserver.WithReadOnly(cli.ReadOnly),
	), ts
}

// accountFromEnv returns the MCP server for the TP_USERNAME/TP_PASSWORD account.
func accountFromEnv(logger *slog.Logger) (*mcp.Server, oauth2.TokenSource, error) {
	creds := session.Credentials{Username: os.Getenv("TP_USERNAME"), Password: os.Getenv("TP_PASSWORD")}
	if creds.Username == "" || creds.Password == "" {
		return nil, nil, errors.New("missing required environment variables: TP_USERNAME, TP_PASSWORD")
	}
	s, ts := newTrainingPeaksServer(creds, cli.SessionFile, logger)
	return s, ts, nil
}

// runStdio serves the MCP protocol via stdin/stdout. There is no listener to
// unblock, so credentials are validated up front.
func runStdio(logger *slog.Logger) error {
	mcpServer, ts, err := accountFromEnv(logger)
	if err != nil {
		return err
	}
	if _, err := ts.Token(); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	logger.Info("MCP server started", "transport", "stdio")
	return mcpServer.Run(context.Background(), &mcp.StdioTransport{})
}

// runSSE serves the MCP protocol over HTTP.
func runSSE(logger *slog.Logger) error {
	mcpServer, ts, err := accountFromEnv(logger)
	if err != nil {
		return err
	}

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

	addr := net.JoinHostPort(cli.SSE.Host, strconv.Itoa(cli.SSE.Port))
	appURL := cli.SSE.AppURL
	if appURL == "" {
		appURL = "http://" + addr
	}

	authServer, err := oauth.NewProvider(appURL, privateKey, clientID, cli.OAuthFile)
	if err != nil {
		return fmt.Errorf("create OAuth provider: %w", err)
	}

	credentialServers := func(creds session.Credentials) (*mcp.Server, error) {
		s, ts := newTrainingPeaksServer(creds, filepath.Join(cli.SessionDir, creds.Key()+".json"), logger)
		// Log in now so invalid credentials fail the request instead of the
		// first tool call.
		if _, err := ts.Token(); err != nil {
			return nil, err
		}
		return s, nil
	}

	srv := server.NewServer(appURL, mcpServer, credentialServers, authServer, server.WithLogger(logger))
	srv.Addr = addr

	// Bind the listener immediately and warm the token in the background: a
	// slow browser login must never block incoming MCP handshakes. Tool calls
	// authenticate lazily if warmup has not finished or gave up.
	go warmup(ts, logger)

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("MCP server started", "transport", "sse", "addr", addr, "endpoint", server.SSEPath, "auth", "enabled")

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdownCtx.Done()

	logger.Info("shutting down...")

	// Short timeout: streaming connections won't close gracefully anyway.
	timeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(timeout); err != nil {
		logger.Debug("graceful shutdown timed out, forcing close", "error", err)
		srv.Close()
	}
	logger.Info("MCP server stopped")

	return nil
}

// warmup logs in to TrainingPeaks, retrying transient failures with backoff.
func warmup(ts oauth2.TokenSource, logger *slog.Logger) {
	backoff := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 5 * time.Minute}
	for attempt := 0; ; attempt++ {
		_, err := ts.Token()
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
}
