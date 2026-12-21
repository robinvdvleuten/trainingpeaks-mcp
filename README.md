# TrainingPeaks MCP Server

An [MCP](https://modelcontextprotocol.io/) server that exposes TrainingPeaks fitness data to AI assistants. Access your workouts, performance metrics (CTL/ATL/TSB), peaks/PRs, equipment, events, and settings through natural language.

## Features

- **MCP tools** to read TrainingPeaks data and make common changes (notes, comments, metrics, availability, copying workouts); `--read-only` removes every tool that can change data
- **Runs locally over stdio** for Claude Desktop, Claude Code, Cursor and other local clients
- **Optional self-hosting over HTTP** with OAuth 2.0 + PKCE, for claude.ai, the Claude mobile apps and ChatGPT
- **Token caching** - tokens are cached on disk and refreshed with the TrainingPeaks session cookie; the browser login only runs when that fails
- **Docker image** with headless Chrome built in, for amd64 and arm64

## Getting started

You need an MCP client such as Claude Code or Claude Desktop, and your TrainingPeaks username (not your
email address) and password. The server logs in to TrainingPeaks with a headless Chrome, so the binary
needs Chrome or Chromium installed; the Docker image has it built in.

**1. Install it** with [Homebrew](https://brew.sh):

```bash
brew install --cask robinvdvleuten/tap/trainingpeaks-mcp
```

Each [release](https://github.com/robinvdvleuten/trainingpeaks-mcp/releases/latest) also has archives for
macOS, Linux and Windows, and `.deb`, `.rpm` and `.apk` packages. To run it in Docker instead, see
[Docker](#docker).

**2. Connect your MCP client,** read-only to begin with. For Claude Code:

```bash
claude mcp add trainingpeaks -e TP_USERNAME=your-username -e TP_PASSWORD=your-password -- "$(command -v trainingpeaks-mcp)" --read-only
```

**3. Ask your agent** something like "How did my training load develop over the last six weeks?"

When you're happy with what it does, add the server again without `--read-only` to allow changes. To use it
from claude.ai, the Claude mobile apps or ChatGPT, see [Self-hosting](#self-hosting).

### Docker

The image is `ghcr.io/robinvdvleuten/trainingpeaks-mcp`. The `trainingpeaks-mcp` volume keeps the
TrainingPeaks token between runs, so not every start needs a browser login. For Claude Code:

```bash
claude mcp add trainingpeaks -e TP_USERNAME=your-username -e TP_PASSWORD=your-password -- docker run -i --rm -e TP_USERNAME -e TP_PASSWORD -v trainingpeaks-mcp:/data ghcr.io/robinvdvleuten/trainingpeaks-mcp --read-only
```

### From source

With [Go](https://go.dev/dl/), which downloads the exact version this project needs by itself:

```bash
go install github.com/robinvdvleuten/trainingpeaks-mcp@latest
```

## Configuration

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `TP_USERNAME` | Yes | TrainingPeaks username (not email) |
| `TP_PASSWORD` | Yes | TrainingPeaks password |
| `OAUTH_CLIENT_ID` | SSE only | OAuth client ID your MCP client is configured with; it is not a secret |
| `OAUTH_PRIVATE_KEY` | SSE only | PEM-encoded RSA key that signs OAuth tokens; keep it stable so issued tokens survive restarts |
| `HOST` | No | SSE host, default `localhost` |
| `PORT` | No | SSE port, default `8080` |
| `APP_URL` | No | Public URL used as OAuth issuer/resource base |
| `OAUTH_REDIRECT_URIS` | No | Comma-separated OAuth callback URLs of the clients allowed to connect, default `https://claude.ai/api/mcp/auth_callback` |
| `SESSION_FILE` | No | Token cache path, default `.session.json` |
| `OAUTH_FILE` | No | OAuth grant session cache path, default `.oauth.json` |
| `CHROME_PATH` | No | Chrome executable path for browser automation |
| `LOG_LEVEL` | No | `debug`, `info`, `warn`, or `error` |
| `READ_ONLY` | No | `true` removes every tool that can change TrainingPeaks data (same as `--read-only`) |

### CLI Options

```
Usage: trainingpeaks-mcp [flags] <command>

Commands:
  stdio   Serve via stdin/stdout (default)
  sse     Serve over HTTP with OAuth (self-hosting)

Global flags:
  -l, --log-level="info"               Log level ($LOG_LEVEL)
  -s, --session-file=".session.json"   TrainingPeaks API token cache path ($SESSION_FILE)
      --oauth-file=".oauth.json"       OAuth grant session cache path ($OAUTH_FILE)
      --chrome-path=STRING             Chrome executable path ($CHROME_PATH)
      --read-only                      Remove tools that change TrainingPeaks data ($READ_ONLY)

SSE flags:
  -H, --host="localhost"               Host to bind ($HOST)
  -p, --port=8080                      Port to bind ($PORT)
  -a, --app-url=STRING                 Public application URL ($APP_URL)
      --oauth-redirect-uri=URL,...     Allowed OAuth callback URLs ($OAUTH_REDIRECT_URIS)
```

CLI flags take precedence over environment variables.

Token cache files are written with restricted `0600` permissions.

## Client Setup

Claude Desktop (`~/Library/Application Support/Claude/claude_desktop_config.json`), Cursor
(`.cursor/mcp.json`) and most other clients take the same JSON. `command` is the full path to the binary,
which `command -v trainingpeaks-mcp` prints:

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "command": "/opt/homebrew/bin/trainingpeaks-mcp",
      "args": ["--read-only"],
      "env": {
        "TP_USERNAME": "your-trainingpeaks-username",
        "TP_PASSWORD": "your-password"
      }
    }
  }
}
```

With Docker, use `"command": "docker"` and put the rest of the `docker run` command from [Docker](#docker)
in `args`.

## Self-hosting

Local MCP servers only work in the desktop app that starts them. claude.ai, the Claude mobile apps and
ChatGPT connect from their own cloud, so they need the server reachable over public HTTPS. The `sse`
command serves that: you run it yourself, for your own TrainingPeaks account. There is no shared hosted
instance.

```bash
export TP_USERNAME="your-trainingpeaks-username"
export TP_PASSWORD="your-password"
export OAUTH_CLIENT_ID="my-mcp-client"                   # any value; enter the same one in your client
export OAUTH_PRIVATE_KEY="$(cat oauth-private-key.pem)"  # create once: openssl genrsa -out oauth-private-key.pem 2048
export APP_URL="https://tp.example.com"                  # the public HTTPS URL clients use

trainingpeaks-mcp sse --host 0.0.0.0
```

Put it behind a reverse proxy or tunnel that terminates HTTPS. The MCP endpoint is `/sse`; clients
discover the OAuth metadata from the server root.

When a client connects, the server shows an approval page that asks for your TrainingPeaks password
(`TP_PASSWORD`). The client ID is not a secret, so this page is what stops other people from connecting
to your account. Wrong passwords are slowed down, but use a strong TrainingPeaks password.

Only the callback URLs in `OAUTH_REDIRECT_URIS` can receive tokens. The default allows claude.ai, which
also covers Claude Desktop and the mobile apps once you add the connector on claude.ai. For ChatGPT, add
the callback URL that ChatGPT shows when you create the connector:

```bash
export OAUTH_REDIRECT_URIS="https://claude.ai/api/mcp/auth_callback,https://chatgpt.com/connector/oauth/<your-id>"
```

### Self-hosting with Docker

Run the image with `sse`. The volume keeps the token and the OAuth grants, so clients stay signed in across
restarts:

```bash
docker run -d -p 8080:8080 -v trainingpeaks-mcp:/data \
  -e TP_USERNAME -e TP_PASSWORD -e OAUTH_CLIENT_ID -e OAUTH_PRIVATE_KEY -e APP_URL \
  ghcr.io/robinvdvleuten/trainingpeaks-mcp sse
```

### Deploy to Fly.io

The repo ships a [`fly.toml`](fly.toml) template that runs the released image: one always-on Machine with
1 GB of memory (headless Chrome needs it) and a volume for the token and OAuth caches. This costs money on
Fly; check their pricing first.

```bash
mkdir trainingpeaks-mcp && cd trainingpeaks-mcp
curl -fsSLO https://raw.githubusercontent.com/robinvdvleuten/trainingpeaks-mcp/main/fly.toml

# Create the app from the template without deploying yet; pick a unique name
fly launch --copy-config --no-deploy --name your-app-name

openssl genrsa -out oauth-private-key.pem 2048
fly secrets set \
  TP_USERNAME="your-trainingpeaks-username" \
  TP_PASSWORD="your-password" \
  OAUTH_CLIENT_ID="my-mcp-client" \
  OAUTH_PRIVATE_KEY="$(cat oauth-private-key.pem)" \
  APP_URL="https://your-app-name.fly.dev"

fly deploy
```

Then add a custom connector in claude.ai or ChatGPT with the URL `https://your-app-name.fly.dev/sse` and your
`OAUTH_CLIENT_ID`. For ChatGPT, also set `OAUTH_REDIRECT_URIS` as described above. Keep
`oauth-private-key.pem` somewhere safe: a new key invalidates the tokens clients already hold. Run
`fly deploy` again to update to the latest release.

## MCP Tools

Tools marked **write** change TrainingPeaks data; tools that overwrite or remove data also carry the MCP
`destructiveHint`. Write tools are registered by default. Start the server with `--read-only` (or
`READ_ONLY=true`) to remove them, so clients cannot list or call them.

Most tools require `athleteId`; call `get_profile` and read `athleteId` from that response first.
`get_groups` / `get_group_athletes` are coach-scoped and take no `athleteId`; neither does
`search_strength_exercises`.

### Profile & Settings

| Tool | Access | Description |
|------|--------|-------------|
| `get_profile` | read | Get the signed-in user's profile, including `athleteId` and, for a coach, the athletes they coach |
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

### Training Plans

| Tool | Access | Description |
|------|--------|-------------|
| `get_training_plans` | read | List the training plans you bought, were shared or wrote |
| `get_training_plan` | read | Get one plan: weekly hours and distance, time per sport, when you applied it |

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
| `search_strength_exercises` | read | Search the strength workout builder's exercise library by name or muscle group |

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
4. Caches the token and session cookie to `.session.json`

Later requests refresh the token with the cached session cookie; the browser only runs when that fails.

## Endpoints

| Endpoint | Auth | Description |
|----------|------|-------------|
| `/sse` | OAuth bearer token | MCP streamable HTTP transport |
| `/.well-known/oauth-protected-resource` | None | RFC 9728 metadata |
| `/.well-known/oauth-authorization-server` | None | RFC 8414 metadata |
| `/.well-known/openid-configuration` | None | OIDC discovery |
| `/.well-known/jwks.json` | None | JSON Web Key Set |
| `/authorize` | Owner password (`TP_PASSWORD`) | OAuth authorization endpoint; approval page |
| `/token` | None | OAuth token endpoint |
| `/health` | None | Health check |

## License

MIT © [Robin van der Vleuten](https://robinvdvleuten.nl). See [LICENSE](LICENSE) for more information.
