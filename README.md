# TrainingPeaks MCP Server

An [MCP](https://modelcontextprotocol.io/) server that exposes TrainingPeaks fitness data to AI assistants. Access your workouts, performance metrics (CTL/ATL/TSB), peaks/PRs, equipment, events, and settings through natural language.

## Features

- **MCP tools** to read TrainingPeaks data and make common changes (notes, comments, metrics, availability, copying workouts); `--read-only` removes every tool that can change data
- **Stdio transport** for local clients like Cursor and Claude Desktop
- **HTTP/SSE transport with OAuth 2.0 + PKCE** for hosted clients like ChatGPT
- **Hosted `/mcp` endpoint** where each client brings its own TrainingPeaks credentials via HTTP Basic auth
- **Token caching** - browser auth only runs when token expires (~23h)
- **Docker ready** with chromedp/headless-shell

## Quick Start

```bash
# Clone and build
git clone https://github.com/robinvdvleuten/trainingpeaks-mcp.git
cd trainingpeaks-mcp
go build -o trainingpeaks-mcp .

# Set TrainingPeaks credentials
export TP_USERNAME="your-trainingpeaks-username"  # NOT email
export TP_PASSWORD="your-password"

# Run over stdio (default)
./trainingpeaks-mcp

# Or run HTTP/SSE mode for ChatGPT-style OAuth clients
export OAUTH_CLIENT_ID="chatgpt-mcp-client"
export OAUTH_PRIVATE_KEY="$(openssl genrsa 2048)"
./trainingpeaks-mcp sse
```

## Configuration

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `TP_USERNAME` | Yes | TrainingPeaks username (not email) |
| `TP_PASSWORD` | Yes | TrainingPeaks password |
| `OAUTH_CLIENT_ID` | SSE only | Pre-registered OAuth client ID |
| `OAUTH_PRIVATE_KEY` | SSE only | PEM-encoded RSA key that signs OAuth tokens; keep it stable so issued tokens survive restarts |
| `HOST` | No | SSE host, default `localhost` |
| `PORT` | No | SSE port, default `8080` |
| `APP_URL` | No | Public URL used as OAuth issuer/resource base |
| `SESSION_FILE` | No | Token cache path, default `.session.json` |
| `SESSION_DIR` | No | Per-credential token cache dir for `/mcp`, default `.sessions` |
| `OAUTH_FILE` | No | OAuth grant session cache path, default `.oauth.json` |
| `CHROME_PATH` | No | Chrome executable path for browser automation |
| `LOG_LEVEL` | No | `debug`, `info`, `warn`, or `error` |
| `READ_ONLY` | No | `true` removes every tool that can change TrainingPeaks data (same as `--read-only`) |

### CLI Options

```
Usage: trainingpeaks-mcp [flags] <command>

Commands:
  stdio   Serve via stdin/stdout (default)
  sse     Serve via HTTP/SSE

Global flags:
  -l, --log-level="info"               Log level ($LOG_LEVEL)
  -s, --session-file=".session.json"   TrainingPeaks API token cache path ($SESSION_FILE)
      --session-dir=".sessions"          Per-credential token cache dir for /mcp ($SESSION_DIR)
      --oauth-file=".oauth.json"         OAuth grant session cache path ($OAUTH_FILE)
      --chrome-path=STRING             Chrome executable path ($CHROME_PATH)

SSE flags:
  -H, --host="localhost"               Host to bind ($HOST)
  -p, --port=8080                      Port to bind ($PORT)
  -a, --app-url=STRING                 Public application URL ($APP_URL)
```

CLI flags take precedence over environment variables.

Token cache files are written with restricted `0600` permissions.

## Client Setup

### Cursor (Local Stdio)

Add to `.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "command": "/path/to/trainingpeaks-mcp",
      "env": {
        "TP_USERNAME": "your-trainingpeaks-username",
        "TP_PASSWORD": "your-password"
      }
    }
  }
}
```

### Claude Desktop (Local Stdio)

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "command": "/path/to/trainingpeaks-mcp",
      "env": {
        "TP_USERNAME": "your-trainingpeaks-username",
        "TP_PASSWORD": "your-password"
      }
    }
  }
}
```

### ChatGPT (HTTP/SSE)

Run the server in SSE mode and configure the MCP connector with:

- Server URL: `http://localhost:8080` or your public `APP_URL`
- OAuth Client ID: your `OAUTH_CLIENT_ID` value

The MCP endpoint itself is `/sse`; clients discover OAuth metadata from the server root.

### Hosted `/mcp` (bring your own credentials)

The `/mcp` endpoint needs no server-side OAuth. Each client sends its own TrainingPeaks
username and password as HTTP Basic auth, and the server signs in on their behalf (the
login runs once per credential and is cached). Configure it as a remote MCP server:

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "url": "https://trainingpeaks.fly.dev/mcp",
      "headers": {
        "Authorization": "Basic <base64(username:password)>"
      }
    }
  }
}
```

Because Basic auth travels on every request, use it over HTTPS only (the hosted deployment
forces HTTPS). The first request for a new credential triggers a browser login and may take
several seconds; subsequent requests reuse the cached session.

## Docker

```bash
# Build
docker build -t trainingpeaks-mcp .

# Run (--shm-size is required for Chromium)
docker run -d \
  -p 8080:8080 \
  -e TP_USERNAME="user" \
  -e TP_PASSWORD="pass" \
  -e OAUTH_CLIENT_ID="chatgpt-mcp-client" \
  -e OAUTH_PRIVATE_KEY="$(cat oauth-key.pem)" \
  --shm-size=2g \
  trainingpeaks-mcp ./trainingpeaks-mcp sse --host 0.0.0.0
```

The image uses `chromedp/headless-shell:stable` (~200-250MB) with proper signal handling via tini.

## MCP Tools

Tools marked **write** change TrainingPeaks data; tools that overwrite or remove data also carry the MCP
`destructiveHint`. Write tools are registered by default. Start the server with `--read-only` (or
`READ_ONLY=true`) to remove them, so clients cannot list or call them.

Most tools require `athleteId`; call `get_profile` and read `athleteId` from that response first.
`get_groups` / `get_group_athletes` are coach-scoped and take no `athleteId`; `search_exercises` needs no
account context.

### Profile & Settings

| Tool | Access | Description |
|------|--------|-------------|
| `get_profile` | read | Get the signed-in user's profile, including `athleteId` |
| `get_settings` | read | Get training zones, thresholds, profile |
| `get_pool_length_settings` | read | Get pool length options |
| `get_workout_types` | read | Get master list of workout types and subtypes |
| `get_zone_methods` | read | List zone calculation methods per metric (power, heart rate, speed) with their zone labels |

### Workouts

| Tool | Access | Description |
|------|--------|-------------|
| `get_workouts` | read | List workouts in a date range, including planned targets and normalized interval structure when TrainingPeaks returns them |
| `get_workout` | read | Get a single workout, including completed summary fields, planned targets, normalized interval structure, and raw structure when available |
| `get_workout_details` | read | Get workout zones, mean-maxes, and file info |
| `get_workout_detail_data` | read | Get detailed workout stats: totals, laps, peak curves, optional samples |
| `get_workout_analysis` | read | Get workout analysis: totals, data channels with zones, laps, optional time series |
| `copy_workout` | **write** | Copy a workout's planned fields and structure to another date |
| `pair_workouts` | **write** | Pair a completed workout with a planned one |
| `unpair_workout` | **write** | Split a paired workout back into planned and completed |
| `get_workout_comments` | read | Get the athlete and coach comment thread on a workout |
| `add_workout_comment` | **write** | Add a comment to a workout's thread |
| `get_workout_private_note` | read | Get the private note on a workout |
| `set_workout_private_note` | **write** | Set or clear the private note on a workout |

### Calendar

| Tool | Access | Description |
|------|--------|-------------|
| `get_calendar_notes` | read | List calendar notes in a date range |
| `get_calendar_note` | read | Get one calendar note |
| `create_calendar_note` | **write** | Create a calendar note |
| `update_calendar_note` | **write** | Change a calendar note's title, description, date or visibility |
| `get_calendar_note_comments` | read | Get the comments on a calendar note |
| `add_calendar_note_comment` | **write** | Add a comment to a calendar note |
| `get_availability` | read | List availability periods |
| `create_availability` | **write** | Mark dates unavailable, or limited to some sports |
| `delete_availability` | **write** | Remove an availability entry |
| `get_atp` | read | Get Annual Training Plan weeks: TSS targets, periods, races |

### Workout Library

| Tool | Access | Description |
|------|--------|-------------|
| `get_libraries` | read | List workout library folders |
| `get_library_items` | read | List the templates in a library |
| `get_library_item` | read | Get one template, including its structure |
| `schedule_library_item` | **write** | Put a template on the calendar as a planned workout |

### Performance & Peaks

| Tool | Access | Description |
|------|--------|-------------|
| `get_performance_data` | read | Get CTL/ATL/TSB fitness metrics |
| `get_weekly_summary` | read | Get a week's actual and planned totals with end-of-week fitness |
| `get_peaks` | read | Get peaks for sport+type (power, HR, etc.) |
| `get_all_peaks` | read | Get all peaks for a sport |
| `get_workout_personal_records` | read | Get the personal records set in one workout |

### Health & Nutrition

| Tool | Access | Description |
|------|--------|-------------|
| `get_metrics` | read | Get health metrics (weight, HRV, sleep, …) for a date range |
| `log_metrics` | **write** | Log weight, pulse, HRV, sleep, SpO2, steps, RMR or injury for a date |
| `get_nutrition` | read | Get nutrition data for a date range |
| `update_nutrition_settings` | **write** | Set planned daily calories |

### Equipment & Events

| Tool | Access | Description |
|------|--------|-------------|
| `get_equipment` | read | List bikes, shoes, etc. |
| `get_events` | read | List races and events (each event includes a normalized `distanceKm` derived from TrainingPeaks' inconsistent raw distance/units) |
| `get_focus_event` | read | Get the A-priority focus event |
| `get_next_planned_event` | read | Get the next planned event |

### Strength

| Tool | Access | Description |
|------|--------|-------------|
| `get_strength_workouts` | read | List structured strength workouts in a date range |
| `get_strength_workout` | read | Get a single structured strength workout |
| `get_strength_workout_summary` | read | Get a strength workout's completion summary (blocks, sets, compliance, RPE, feel) |
| `get_strength_library_items` | read | List the strength workout templates in a workout library |
| `schedule_strength_library_item` | **write** | Put a strength template on the calendar as a planned strength workout |
| `search_exercises` | read | Search the built-in strength exercise library by name or muscle group (offline, no API call) |

### Athlete Groups (coach accounts)

| Tool | Access | Description |
|------|--------|-------------|
| `get_groups` | read | List the coach's athlete groups (TrainingPeaks tags) |
| `get_group_athletes` | read | List the athletes in one group, with names resolved from the roster |

## Architecture

```
main.go           # Entry point, CLI parsing, wiring
├── server/       # HTTP/SSE server with OAuth middleware
├── mcp/          # MCP server + tool handlers
├── api/          # TrainingPeaks API client
└── session/      # Browser-based TrainingPeaks token capture
```

**Design principles:**

- `api/` has zero MCP knowledge
- `mcp/` tool handlers are thin wrappers (no business logic)
- Token caching in `.session.json` survives restarts

## Development

```bash
# Run tests
go test ./...

# Run stdio mode
TP_USERNAME=user TP_PASSWORD=pass go run .

# Run SSE mode
TP_USERNAME=user TP_PASSWORD=pass OAUTH_CLIENT_ID=test-client OAUTH_PRIVATE_KEY="$(openssl genrsa 2048)" go run . sse

# Check HTTP health in SSE mode
curl http://localhost:8080/health
```

### Adding a Tool

1. Add method to `api/{service}.go`
2. Create input struct in `mcp/tools.go` (json tags only)
3. Add output wrapper if return is slice/primitive
4. Register with `mcp.AddTool()` in appropriate function

## Authentication Flow

TrainingPeaks uses complex SPA authentication. The server captures TrainingPeaks API tokens via browser automation:

1. Headless Chrome navigates to `home.trainingpeaks.com/login`
2. Submits credentials, follows redirects to `app.trainingpeaks.com`
3. Captures the `/users/v3/token` API response via Chrome DevTools Protocol
4. Caches token to `.session.json` (valid ~23h)

Subsequent startups load cached token - browser only runs when expired.

## Endpoints

| Endpoint | Auth | Description |
|----------|------|-------------|
| `/sse` | OAuth bearer token | MCP streamable HTTP transport |
| `/mcp` | HTTP Basic (TrainingPeaks username/password) | MCP streamable HTTP transport |
| `/.well-known/oauth-protected-resource` | None | RFC 9728 metadata |
| `/.well-known/oauth-authorization-server` | None | RFC 8414 metadata |
| `/.well-known/openid-configuration` | None | OIDC discovery |
| `/.well-known/jwks.json` | None | JSON Web Key Set |
| `/authorize` | None | OAuth authorization endpoint |
| `/token` | None | OAuth token endpoint |
| `/health` | None | Health check |
