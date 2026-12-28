package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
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
	SessionFile string `default:".session.json" env:"SESSION_FILE" help:"Path to the TrainingPeaks session token cache file." short:"s"`
	AuthCookie  string `env:"TP_AUTH_COOKIE" help:"TrainingPeaks Production_tpAuth session cookie (alternative to running 'login')."`
	ReadOnly    bool   `env:"READ_ONLY" help:"Remove all tools that can change TrainingPeaks data."`

	Stdio struct{} `cmd:"" default:"1" help:"Serve MCP via stdin/stdout (default for Claude Desktop, Claude Code, Cursor)."`

	HTTP struct {
		Host   string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
		Port   int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
		AppURL string `env:"APP_URL" help:"Public URL of the server (for OAuth metadata). Defaults to http://HOST:PORT" short:"a"`

		// Built-in single-user OAuth 2.1 + PKCE server options.
		OAuthFile         string   `name:"oauth-file" default:".oauth.json" env:"OAUTH_FILE" help:"Path to the OAuth refresh-grant cache file."`
		OAuthClientID     string   `name:"oauth-client-id" env:"OAUTH_CLIENT_ID" help:"Pre-registered OAuth client ID for built-in OAuth."`
		OAuthPrivateKey   string   `name:"oauth-private-key" env:"OAUTH_PRIVATE_KEY" help:"PEM-encoded RSA private key for built-in OAuth JWT signing."`
		OAuthPassword     string   `name:"oauth-password" env:"OAUTH_PASSWORD" help:"Dedicated approval password for the /authorize consent page."`
		OAuthRedirectURIs []string `name:"oauth-redirect-uri" default:"https://claude.ai/api/mcp/auth_callback" env:"OAUTH_REDIRECT_URIS" help:"Allowed OAuth callback URLs (comma-separated)."`

		// Optional external OIDC/JWKS mode (skips built-in OAuth when set).
		OIDCIssuer   string `name:"oidc-issuer" env:"OIDC_ISSUER" help:"External OIDC issuer URL. When set, delegates auth to this IdP instead of running the built-in OAuth server."`
		OIDCJWKSURL  string `name:"oidc-jwks-url" env:"OIDC_JWKS_URL" help:"Explicit JWKS URL for the external IdP (auto-discovered from issuer when omitted)."`
		OIDCAudience string `name:"oidc-audience" env:"OIDC_AUDIENCE" help:"Expected JWT audience (aud) when using an external OIDC provider."`
	} `cmd:"" help:"Serve MCP over Streamable HTTP at /mcp with OAuth 2.1 or external OIDC."`

	Login struct {
		Cookie    string `help:"TrainingPeaks Production_tpAuth cookie value (skips interactive prompt)."`
		NoBrowser bool   `name:"no-browser" help:"Do not open the TrainingPeaks login page in your browser."`
	} `cmd:"" help:"Authenticate with TrainingPeaks using a browser session cookie and save it to --session-file."`

	Version struct{} `cmd:"" help:"Print the server version."`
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
	case "http":
		err = runHTTP(logger)
	case "login":
		err = runLogin(logger)
	case "version":
		fmt.Println(mcpserver.BuildVersion())
		return
	}
	if err != nil {
		logger.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func buildMCPServer(logger *slog.Logger) (*mcp.Server, *session.TokenSource) {
	ts := session.NewTokenSource(cli.AuthCookie, cli.SessionFile, session.WithLogger(logger))
	client := api.NewClient(ts, api.WithLogger(logger))
	srv := mcpserver.NewServer(client,
		mcpserver.WithLogger(logger.With("component", "mcp")),
		mcpserver.WithReadOnly(cli.ReadOnly),
	)
	return srv, ts
}

// runStdio serves MCP via stdin/stdout. Token warmup runs in the background so
// the client handshake never blocks on network I/O; auth errors surface cleanly
// on the first tool call.
func runStdio(logger *slog.Logger) error {
	mcpServer, ts := buildMCPServer(logger)
	go warmup(ts, logger)

	logger.Info("MCP server started", "transport", "stdio", "version", mcpserver.BuildVersion())
	return mcpServer.Run(context.Background(), &mcp.StdioTransport{})
}

// runHTTP serves MCP over Streamable HTTP at /mcp.
func runHTTP(logger *slog.Logger) error {
	mcpServer, ts := buildMCPServer(logger)

	addr := net.JoinHostPort(cli.HTTP.Host, strconv.Itoa(cli.HTTP.Port))
	appURL := cli.HTTP.AppURL
	if appURL == "" {
		appURL = "http://" + addr
	}

	validator, authMode, err := buildHTTPAuth(appURL)
	if err != nil {
		return err
	}

	srv := server.NewServer(appURL, mcpServer, validator, server.WithLogger(logger))
	srv.Addr = addr

	go warmup(ts, logger)

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("MCP server started",
		"transport", "http",
		"version", mcpserver.BuildVersion(),
		"addr", addr,
		"endpoint", server.MCPPath,
		"auth", authMode,
	)

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdownCtx.Done()

	logger.Info("shutting down...")

	timeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(timeout); err != nil {
		logger.Debug("graceful shutdown timed out, forcing close", "error", err)
		srv.Close()
	}
	logger.Info("MCP server stopped")
	return nil
}

func buildHTTPAuth(appURL string) (server.TokenValidator, string, error) {
	if cli.HTTP.OIDCIssuer != "" {
		verifier, err := oauth.NewExternalVerifier(
			cli.HTTP.OIDCIssuer,
			cli.HTTP.OIDCJWKSURL,
			cli.HTTP.OIDCAudience,
		)
		if err != nil {
			return nil, "", fmt.Errorf("create external OIDC verifier: %w", err)
		}
		return verifier, "external-oidc", nil
	}

	if cli.HTTP.OAuthClientID == "" {
		return nil, "", errors.New("missing OAuth client ID: set --oauth-client-id / OAUTH_CLIENT_ID (or --oidc-issuer for external OIDC)")
	}
	if cli.HTTP.OAuthPrivateKey == "" {
		return nil, "", errors.New("missing OAuth private key: set --oauth-private-key / OAUTH_PRIVATE_KEY")
	}
	if cli.HTTP.OAuthPassword == "" {
		return nil, "", errors.New("missing OAuth approval password: set --oauth-password / OAUTH_PASSWORD")
	}

	privateKey, err := oauth.ParseRSAPrivateKeyPEM([]byte(cli.HTTP.OAuthPrivateKey))
	if err != nil {
		return nil, "", fmt.Errorf("load OAuth private key: %w", err)
	}

	provider, err := oauth.NewProvider(
		appURL,
		privateKey,
		cli.HTTP.OAuthClientID,
		cli.HTTP.OAuthRedirectURIs,
		cli.HTTP.OAuthPassword,
		cli.HTTP.OAuthFile,
	)
	if err != nil {
		return nil, "", fmt.Errorf("create OAuth provider: %w", err)
	}
	return provider, "builtin-oauth", nil
}

func runLogin(logger *slog.Logger) error {
	cookie := cli.Login.Cookie
	if cookie == "" {
		cookie = cli.AuthCookie
	}

	if cookie == "" {
		fmt.Fprintln(os.Stderr, "Sign in to TrainingPeaks in your browser:")
		fmt.Fprintf(os.Stderr, "  %s\n\n", session.LoginURL)
		if !cli.Login.NoBrowser {
			_ = openBrowser(session.LoginURL)
		}
		fmt.Fprintf(os.Stderr, "After signing in, copy the %q cookie from DevTools (Application -> Cookies -> https://app.trainingpeaks.com) and paste it below.\n", session.AuthCookieName)
		fmt.Fprint(os.Stderr, "Production_tpAuth cookie: ")

		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read cookie: %w", err)
		}
		cookie = strings.TrimSpace(line)
	}

	clean := session.NormalizeCookie(cookie)
	if clean == "" {
		return errors.New("no cookie provided")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	token, err := session.ExchangeCookie(ctx, clean, session.WithLogger(logger))
	if err != nil {
		return fmt.Errorf("verify cookie with TrainingPeaks: %w", err)
	}
	if err := session.Save(cli.SessionFile, token); err != nil {
		return fmt.Errorf("save session file %s: %w", cli.SessionFile, err)
	}

	// Verify profile access so the user sees immediately which account is linked.
	client := api.NewClient(oauth2.StaticTokenSource(token), api.WithLogger(logger))
	user, err := client.User.Get(ctx)
	if err != nil {
		fmt.Fprintf(os.Stdout, "Session saved to %s (expires in %s).\n", cli.SessionFile, time.Until(token.Expiry).Round(time.Minute))
		return nil
	}

	fmt.Fprintf(os.Stdout, "Signed in as %s %s (athleteId=%d).\n", user.FirstName, user.LastName, user.AthleteID)
	fmt.Fprintf(os.Stdout, "Session saved to %s (access token expires in %s; session cookie rotates automatically).\n",
		cli.SessionFile, time.Until(token.Expiry).Round(time.Minute))
	return nil
}

func openBrowser(rawURL string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", rawURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	default:
		cmd = exec.Command("xdg-open", rawURL)
	}
	return cmd.Start()
}

// warmup exchanges the session cookie in the background, retrying transient
// failures with backoff. Missing or expired cookies stop immediately.
func warmup(ts oauth2.TokenSource, logger *slog.Logger) {
	backoff := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 5 * time.Minute}
	for attempt := 0; ; attempt++ {
		_, err := ts.Token()
		if err == nil {
			return
		}
		if errors.Is(err, session.ErrNotAuthenticated) || errors.Is(err, session.ErrSessionExpired) {
			logger.Warn("TrainingPeaks session not ready", "error", err)
			return
		}
		if attempt >= len(backoff) {
			logger.Warn("token warmup giving up; will retry lazily on first tool call", "error", err)
			return
		}
		logger.Warn("token warmup failed; retrying", "attempt", attempt+1, "retry_in", backoff[attempt], "error", err)
		time.Sleep(backoff[attempt])
	}
}
