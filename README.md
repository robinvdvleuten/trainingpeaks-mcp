# TrainingPeaks MCP Server

An [MCP](https://modelcontextprotocol.io/) server that exposes TrainingPeaks fitness data to AI assistants. Access your workouts, performance metrics (CTL/ATL/TSB), peaks/PRs, equipment, events, strength workouts, and settings through natural language.

> **Note:** This is an unofficial community project built against TrainingPeaks' undocumented web API and is not affiliated with or endorsed by TrainingPeaks / Peaksware. Upstream API changes may occasionally break endpoints.

## Features

- **Task-oriented MCP tools** with optional `athleteId` (defaults to the signed-in athlete, overridable for coaches) and progressive detail flags (`--read-only` removes all write tools)
- **Pure Go, zero-browser runtime** — authenticates via TrainingPeaks' renewable `Production_tpAuth` session cookie (with a `login` helper subcommand), producing a tiny distroless Docker image
- **Local-first over stdio** for Claude Desktop, Claude Code, Cursor, and other desktop clients
- **Self-hostable over Streamable HTTP (`/mcp`)** with either a built-in lightweight OAuth 2.1 + PKCE server (dedicated approval password) or an external OIDC/JWKS identity provider (Auth0, Cloudflare Access, Okta, Authelia, etc.)
- **Resilient API client** — automatic 401 retry with token invalidation and in-memory TTL caching for slow-changing endpoints

## Getting started

**1. Install** with [Homebrew](https://brew.sh) (or grab an archive / `.deb` / `.rpm` / `.apk` from [releases](https://github.com/robinvdvleuten/trainingpeaks-mcp/releases/latest)):

```bash
brew install --cask robinvdvleuten/tap/trainingpeaks-mcp
```

Or install from source with Go:

```bash
go install github.com/robinvdvleuten/trainingpeaks-mcp@latest
```

**2. Authenticate once** with TrainingPeaks:

```bash
trainingpeaks-mcp login
```

This opens `https://home.trainingpeaks.com/login` in your browser, prompts for the `Production_tpAuth` cookie (from DevTools → Application → Cookies), verifies it against TrainingPeaks, and saves a `0600` session file at `.session.json`. TrainingPeaks rotates the 30-day session cookie automatically on refresh.

You can also pass the cookie directly via `--cookie` or `TP_AUTH_COOKIE`.

**3. Connect your MCP client** (start with `--read-only` if you want):

```bash
claude mcp add trainingpeaks -- "$(command -v trainingpeaks-mcp)" --session-file "$HOME/.trainingpeaks-session.json" --read-only
```

### Docker

The distroless image is `ghcr.io/robinvdvleuten/trainingpeaks-mcp`. Mount a volume at `/data` so rotated session cookies persist across runs:

```bash
claude mcp add trainingpeaks -e TP_AUTH_COOKIE=your-cookie -- \
  docker run -i --rm -e TP_AUTH_COOKIE -v trainingpeaks-mcp:/data \
  ghcr.io/robinvdvleuten/trainingpeaks-mcp --read-only
```

## Configuration

### CLI Commands & Flags

```
Usage: trainingpeaks-mcp [flags] <command>

Commands:
  stdio     Serve MCP via stdin/stdout (default)
  http      Serve MCP over Streamable HTTP at /mcp
  login     Authenticate with TrainingPeaks and save --session-file
  version   Print the server version

Global flags:
  -l, --log-level="info"               Log level ($LOG_LEVEL)
  -s, --session-file=".session.json"   TrainingPeaks session cache path ($SESSION_FILE)
      --auth-cookie=STRING             Production_tpAuth session cookie ($TP_AUTH_COOKIE)
      --read-only                      Remove all write tools ($READ_ONLY)

HTTP flags:
  -H, --host="localhost"               Host to bind ($HOST)
  -p, --port=8080                      Port to bind ($PORT)
  -a, --app-url=STRING                 Public HTTPS base URL ($APP_URL)
      --oauth-file=".oauth.json"       OAuth refresh-grant cache path ($OAUTH_FILE)
      --oauth-client-id=STRING         Pre-registered OAuth client ID ($OAUTH_CLIENT_ID)
      --oauth-private-key=STRING       PEM RSA private key for JWT signing ($OAUTH_PRIVATE_KEY)
      --oauth-password=STRING          Dedicated approval password for /authorize ($OAUTH_PASSWORD)
      --oauth-redirect-uri=URL,...     Allowed OAuth callback URLs ($OAUTH_REDIRECT_URIS)
      --oidc-issuer=URL                External OIDC issuer (disables built-in OAuth) ($OIDC_ISSUER)
      --oidc-jwks-url=URL              Optional external JWKS URL ($OIDC_JWKS_URL)
      --oidc-audience=STRING           Expected JWT aud claim ($OIDC_AUDIENCE)
```

CLI flags take precedence over environment variables. Session and OAuth files are written atomically with `0600` permissions.

## Client Setup (Claude Desktop / Cursor)

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "command": "/opt/homebrew/bin/trainingpeaks-mcp",
      "args": ["--session-file", "/Users/you/.trainingpeaks-session.json", "--read-only"]
    }
  }
}
```

## Self-hosting over HTTP (`/mcp`)

For remote clients such as claude.ai, Claude mobile, and ChatGPT, run the `http` command behind HTTPS. The MCP endpoint is `/mcp`.

### Option A: Built-in OAuth 2.1 + PKCE

```bash
openssl genrsa -out oauth-private-key.pem 2048

export TP_AUTH_COOKIE="your-Production_tpAuth-cookie"
export OAUTH_CLIENT_ID="my-mcp-client"
export OAUTH_PRIVATE_KEY="$(cat oauth-private-key.pem)"
export OAUTH_PASSWORD="a-strong-dedicated-passphrase"
export APP_URL="https://tp.example.com"

trainingpeaks-mcp http --host 0.0.0.0
```

When a client connects, `/authorize` asks for `OAUTH_PASSWORD` (completely separate from your TrainingPeaks password). Access tokens are stateless RS256 JWTs; refresh tokens rotate and are stored SHA-256 hashed in `OAUTH_FILE`.

For ChatGPT, add its connector callback URL to `OAUTH_REDIRECT_URIS`:

```bash
export OAUTH_REDIRECT_URIS="https://claude.ai/api/mcp/auth_callback,https://chatgpt.com/connector/oauth/<your-id>"
```

### Option B: External OIDC / JWKS

To delegate authentication to an external identity provider (Auth0, Cloudflare Access, Okta, Authelia, etc.), set `OIDC_ISSUER` (and optionally `OIDC_AUDIENCE` / `OIDC_JWKS_URL`). The built-in OAuth server is skipped, `/.well-known/oauth-protected-resource` advertises your issuer, and Bearer JWTs are verified against its JWKS:

```bash
export TP_AUTH_COOKIE="your-Production_tpAuth-cookie"
export APP_URL="https://tp.example.com"
export OIDC_ISSUER="https://your-tenant.auth0.com"
export OIDC_AUDIENCE="https://tp.example.com/mcp"

trainingpeaks-mcp http --host 0.0.0.0
```

### Deploy to Fly.io

The repo includes a [`fly.toml`](fly.toml) template sized for 256 MB RAM (no Chrome needed) and a `/data` volume:

```bash
fly launch --copy-config --no-deploy --name your-app-name

openssl genrsa -out oauth-private-key.pem 2048
fly secrets set \
  TP_AUTH_COOKIE="your-Production_tpAuth-cookie" \
  OAUTH_CLIENT_ID="my-mcp-client" \
  OAUTH_PRIVATE_KEY="$(cat oauth-private-key.pem)" \
  OAUTH_PASSWORD="a-strong-dedicated-passphrase" \
  APP_URL="https://your-app-name.fly.dev"

fly deploy
```

Then add a custom connector with URL `https://your-app-name.fly.dev/mcp` and your `OAUTH_CLIENT_ID`.

## MCP Tools

`athleteId` is optional on every athlete-scoped tool and defaults to the signed-in user's cached `athleteId` (coaches can pass any roster `athleteId` from `get_profile`). Use `--read-only` to omit all write tools.

### Read Tools

| Tool | Description |
|------|-------------|
| `get_profile` | Signed-in user profile, default `athleteId`, and visible roster |
| `get_calendar` | Date-range view; defaults to `workouts` + `strength`, optional `include`: `events`, `notes`, `availability`, `atp` |
| `get_workout` | Single endurance or strength workout (`kind`); progressive `include`: `details`, `detail_data`, `samples`, `analysis`, `time_series`, `comments`, `private_note`, `personal_records`, or `summary` (for strength) |
| `get_weekly_summary` | Monday–Sunday workouts, actual & planned TSS/hours totals, and end-of-week CTL/ATL/TSB |
| `get_performance` | Performance Management Chart data (CTL, ATL, TSB, TSS, IF) |
| `get_peaks` | Personal records for `Bike` or `Run` (specific `prType` or all types in parallel) |
| `get_health_metrics` | Daily health metrics and/or nutrition for a date range |
| `get_events` | Race/goal events by date range, `focus`, `next`, or both |
| `get_equipment` | Bikes, shoes, and distance tracking |
| `get_settings` | Athlete profile settings, HR/power/speed zones, optional pool length settings |
| `get_zone_methods` | Zone calculation methods per metric (cached 24h) |
| `get_workout_types` | Master list of workout types and subtypes (cached 1h) |
| `get_calendar_note` | Single calendar note with optional comments |
| `get_libraries` | Browse workout libraries, items, single item, and optional strength templates |
| `search_strength_exercises` | Search strength workout builder exercise library (cached 30m) |
| `get_training_plans` | List training plans or inspect one plan by `planId` |
| `get_coach_groups` | Coach accounts: list athlete groups or members of one group |

### Write Tools (omitted in `--read-only`)

| Tool | Description |
|------|-------------|
| `set_workout_private_note` | Set or clear a workout's private note |
| `add_workout_comment` | Append a comment to a workout's thread |
| `pair_workouts` | Merge a completed workout with a planned workout |
| `unpair_workout` | Split a paired workout back into planned and completed |
| `copy_workout` | Copy planned workout fields and structure to another date |
| `schedule_library_item` | Schedule a workout library template on a date |
| `schedule_strength_library_item` | Schedule a strength library template on a date |
| `create_calendar_note` | Create a calendar note |
| `update_calendar_note` | Update a calendar note's fields |
| `add_calendar_note_comment` | Append a comment to a calendar note |
| `create_availability` | Mark unavailable or limited-availability dates |
| `delete_availability` | Delete an availability entry |
| `log_health_metrics` | Log daily health metrics |
| `update_nutrition_settings` | Update planned daily calories |

## Development

```bash
go test -race ./...
mise run check
```

To regenerate scrubbed golden contract-test fixtures from a local HAR capture:

```bash
go run ./cmd/redact-har
```
