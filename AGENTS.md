# AGENTS.md - TrainingPeaks MCP Server

This document provides context for AI agents working on this codebase.

## Project Overview

**TrainingPeaks MCP** is a Model Context Protocol (MCP) server that exposes TrainingPeaks fitness data to AI assistants (Claude, Cursor, etc.). It provides tools for reading workouts, performance metrics, peaks/PRs, equipment, events, and settings, plus a small set of write tools (notes, comments, metrics, availability, copying workouts). `--read-only` removes every write tool.

### Commits

Conventional Commits, linted by Vale (`.vale.ini`) in the `commit-msg` hook; the `pre-commit` hook audits the
workflows with zizmor when `.github/` changes. Run `mise run setup` once to install both. A scope is optional and
names the area: a package (`api`, `mcp`, `oauth`, `server`, `session`), `cli` for `main.go`, `docker` for the
Dockerfile and `fly.toml`, or `deps`. The release process reads these messages, so `feat` and `fix` are for changes a
user of the server notices.

### Releases

release-please keeps a release PR open from the commits on `main`. Merging it tags the version, and the
`publish` job runs GoReleaser: archives, `.deb`/`.rpm`/`.apk`, the Homebrew cask, the multi-arch image on
`ghcr.io`, signatures and SBOMs; then `server.json` goes to the MCP registry. The `Dockerfile` is GoReleaser's
and copies a prebuilt binary, so try it with `goreleaser release --snapshot --clean --skip=sign,sbom,publish`.

### Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.26+ (toolchain pinned in go.mod) |
| MCP SDK | `github.com/modelcontextprotocol/go-sdk` |
| Transport | Stdio by default; HTTP/SSE for ChatGPT/OAuth clients |
| OAuth | `github.com/luikyv/go-oidc` (OIDC provider with PKCE) |
| TP Auth | Browser automation via chromedp |
| Logging | `log/slog` to stdout |

## Architecture

```
main.go                    # Entry point: CLI, env, and the one credentials → MCP server wiring
├── server/
│   └── server.go          # HTTP routes: /sse (OAuth), metadata, /health; auth server mounted at /
├── oauth/
│   ├── oauth.go           # Authorization server: fixed client, scopes, endpoints, RFC 8414 metadata
│   ├── login.go           # Owner approval page at /authorize (checks TP_PASSWORD)
│   └── store.go           # File-backed OAuth session store
├── mcp/
│   ├── server.go          # MCP server setup
│   ├── schema.go          # Output schema sanitizer (no boolean subschemas for Claude)
│   ├── tools.go           # Read tool registration (thin wrappers), addTool/addWriteTool
│   ├── write_tools.go     # Write tool registration, left out in --read-only mode
│   ├── weekly_summary.go  # Composed get_weekly_summary tool
│   └── zone_methods.go    # Composed get_zone_methods tool (probes the zone calculator)
├── api/                   # One file per service, holding its endpoints and the types they return
│   ├── api.go             # Client and options
│   ├── http.go            # Requests to tpapi.trainingpeaks.com and api.peakswaresb.com
│   └── raw.go             # Helpers for reading irregular JSON decoded into `any`
├── session/
│   ├── session.go         # Browser-based token capture
│   └── store.go           # Token file store
└── internal/atomicfile/   # Atomic owner-only writes for token/session files
```

### Key Design Principles

1. **Separation of concerns**: `api/` has zero MCP knowledge, `mcp/` only handles protocol, `server/` handles HTTP
2. **1:1 tool mapping**: Each MCP tool maps to exactly one API method
3. **Thin wrappers**: MCP handlers only delegate to API client, no business logic
4. **Constructors**: `api.NewClient(ts, ...)`, `mcp.NewServer(client, ...)` and `server.NewServer(...)` take required dependencies positionally and optional settings as functional options
5. **Derived fields on decode**: fields computed from a payload (`WorkoutSummary.Sport`/`Targets`, `RaceEvent.DistanceKm`) are set in the type's `UnmarshalJSON`, so every endpoint returning the type gets them

## Running the Server

The server is local-first: stdio is the default and the main use. `sse` exists so a user can
self-host the server for their own account (claude.ai, Claude mobile and ChatGPT only reach remote
servers). There is no shared hosted instance and no multi-tenant endpoint; do not add one back.
`fly.toml` is a template for self-hosters (`fly launch --copy-config`), not a deployment of ours: keep it free of an
app name, region, URL and credentials.

The server supports two transport modes:

### Default Mode: Stdio (Claude Desktop, Cursor, etc.)

```bash
# Required environment variables (both modes)
export TP_USERNAME="your-trainingpeaks-username"
export TP_PASSWORD="your-trainingpeaks-password"

# For SSE mode (self-hosting), also required:
export OAUTH_CLIENT_ID="my-mcp-client"  # Client ID the MCP client is configured with; not a secret
export OAUTH_PRIVATE_KEY="$(openssl genrsa 2048)"  # PEM RSA key that signs OAuth tokens

# Default: serve via stdin/stdout
go run .

# Or with explicit command
go run . stdio

# Build and run
go build -o trainingpeaks-mcp .
./trainingpeaks-mcp
```

### SSE Mode (ChatGPT Integration)

```bash
# Serve via HTTP/SSE (requires OAUTH_CLIENT_ID and OAUTH_PRIVATE_KEY)
./trainingpeaks-mcp sse

# Configure host/port
./trainingpeaks-mcp sse --host 0.0.0.0 --port 9000
./trainingpeaks-mcp sse -H 0.0.0.0 -p 9000

# With environment variables (CLI flags take precedence)
HOST=0.0.0.0 PORT=9000 ./trainingpeaks-mcp sse

# Set public URL for production (behind reverse proxy)
./trainingpeaks-mcp sse --app-url https://your-domain.com

# View all options
./trainingpeaks-mcp --help
./trainingpeaks-mcp sse --help
```

The SSE server listens on `http://localhost:8080` by default, with MCP endpoint at `/sse`.

### Server Endpoints

| Endpoint | Auth | Description |
|----------|------|-------------|
| `/sse` | Bearer token | OAuth-protected MCP endpoint for claude.ai/ChatGPT (uses go-sdk NewStreamableHTTPHandler, stateful — Claude Desktop needs the GET stream; the path name is historical — the legacy SSE transport was removed) |
| `/.well-known/oauth-protected-resource` | None | OAuth 2.0 Protected Resource Metadata (RFC 9728) |
| `/.well-known/oauth-authorization-server` | None | OAuth 2.0 Authorization Server Metadata (RFC 8414) |
| `/.well-known/openid-configuration` | None | OIDC Discovery |
| `/.well-known/jwks.json` | None | JSON Web Key Set for token verification |
| `/authorize` | Owner password (`TP_PASSWORD`) | OAuth 2.0 Authorization endpoint; renders the approval page |
| `/token` | None | OAuth 2.0 Token endpoint |
| `/health` | None | Health check endpoint |

### CLI Structure

Global flags (available on all commands):

| Flag | Short | Env Var | Default | Description |
|------|-------|---------|---------|-------------|
| `--log-level` | `-l` | `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `--session-file` | `-s` | `SESSION_FILE` | `.session.json` | Path to the TrainingPeaks API token cache |
| `--oauth-file` | | `OAUTH_FILE` | `.oauth.json` | Path to the OAuth grant session cache |
| `--chrome-path` | | `CHROME_PATH` | | Path to Chrome executable for browser automation |
| `--read-only` | | `READ_ONLY` | `false` | Remove all tools that can change TrainingPeaks data |

**Stdio subcommand:** `trainingpeaks-mcp stdio [flags]` (default if no subcommand specified)
- No additional flags

**SSE subcommand:** `trainingpeaks-mcp sse [flags]`

| Flag | Short | Env Var | Default | Description |
|------|-------|---------|---------|-------------|
| `--host` | `-H` | `HOST` | `localhost` | Host to bind the server to |
| `--port` | `-p` | `PORT` | `8080` | Port to bind the server to |
| `--app-url` | `-a` | `APP_URL` | `http://HOST:PORT` | Public URL of the application (for OAuth issuer) |
| `--oauth-redirect-uri` | | `OAUTH_REDIRECT_URIS` | `https://claude.ai/api/mcp/auth_callback` | Comma-separated OAuth callbacks allowed to receive codes |

**Precedence:** CLI flags > environment variables > defaults

### Startup and authentication timing

Both modes serve MCP immediately; the TrainingPeaks token warm-up for the global account runs
in a background goroutine and failures are logged, not fatal (lazy per-request auth retries on
the first tool call). Never reintroduce a blocking login before `ListenAndServe` or
`mcpServer.Run` — it made cold starts time out for MCP clients.

Robustness invariants (do not regress):

- **One Chrome at a time**: there is one account and one `ReuseTokenSource`, whose lock
  serializes logins; do not create a second token source for the same account.
- **HTTP hygiene**: the server sets `ReadHeaderTimeout`/`IdleTimeout` and caps request
  bodies via `MaxBytesHandler`, but deliberately leaves `WriteTimeout` at 0 (it would kill
  streaming responses). The API client has a 90s overall timeout so a hung TrainingPeaks
  response cannot wedge a tool call.
- **Early token refresh**: `NewTokenSource` uses `ReuseTokenSourceWithExpiry(…, 5*time.Minute)`
  so tokens refresh before, not at, expiry (TrainingPeaks issues 1-hour tokens in practice,
  despite the 23h fallback constant).

### OAuth 2.0 Authentication

The server uses OAuth 2.0 with PKCE for authentication. A single pre-registered public client is configured via
`OAUTH_CLIENT_ID`; it may only redirect to `OAUTH_REDIRECT_URIS`.

**Flow:**
1. Client discovers authorization server via `/.well-known/oauth-authorization-server` or `/.well-known/openid-configuration`
2. Client initiates Authorization Code flow with PKCE to `/authorize`
3. Server renders the approval page (`oauth/login.go`); the user enters `TP_PASSWORD`, which posts to
   `/authorize/{callback_id}`. Wrong passwords are serialized with a 2s delay.
4. Server redirects with an auth code; client exchanges it at `/token`
5. Client accesses `/sse` with Bearer token

**Never auto-approve.** The client ID is public (it's typed into client UIs and the claude.ai callback is shared by
every claude.ai user), so the password check is the only thing between a stranger and the account.

**Client setup:** in claude.ai or ChatGPT, add a custom connector with the server URL `APP_URL/sse` and the
`OAUTH_CLIENT_ID` value. ChatGPT's callback URL is per connector and must be added to `OAUTH_REDIRECT_URIS`.

**Note:** Set `APP_URL` to your public HTTPS URL in production. This URL must exactly match how clients access the server externally.

## MCP Tools

Read tools are registered in `mcp/tools.go` with `addTool` (read-only annotations). Write tools live in
`mcp/write_tools.go` and use `addWriteTool`, which takes `destructive` (overwrites or removes data) and
`idempotent` (repeating has no further effect; creates and comments are not). `registerTools` skips
`registerWriteTools` when the server is built with `mcp.WithReadOnly(true)` (`--read-only` / `READ_ONLY`),
so read-only servers never list write tools.
Most require `athleteId` (from `get_profile`); `get_profile`, `get_workout_types`, the library
tools, `get_groups`/`get_group_athletes` (coach-scoped), `get_zone_methods` (uses the
caller's own user ID), `search_strength_exercises` (the user's builder library) and the training plan tools do not.

---

## Critical Knowledge: MCP Go SDK

### Schema Requirements (Panics at Startup)

The MCP Go SDK (`github.com/modelcontextprotocol/go-sdk`) has strict schema validation that causes **panics at startup** if violated:

#### 1. Output Types Must Be Structs

Primitives (`int`, `string`, `bool`) and slices (`[]T`) are NOT allowed as direct return types.

```go
// ❌ BAD: Panics with "output schema must have type object"
mcp.AddTool(server, &mcp.Tool{Name: "get_count"},
    func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
        *mcp.CallToolResult, int, error,  // int is not an object
    ) {
        return nil, 123, nil
    })

// ❌ BAD: Panics with "output schema must have type object"
mcp.AddTool(server, &mcp.Tool{Name: "get_workouts"},
    func(ctx context.Context, req *mcp.CallToolRequest, input Input) (
        *mcp.CallToolResult, []Workout, error,  // slice is not an object
    ) {
        return nil, workouts, nil
    })
```

#### 2. Wrap Non-Object Returns in Structs

```go
// ✓ GOOD: Wrapper structs for primitives and slices
type CountOutput struct {
    Count int `json:"count"`
}

type WorkoutsOutput struct {
    Workouts []api.WorkoutSummary `json:"workouts"`
}

// Use pointer to struct as return type
mcp.AddTool(server, &mcp.Tool{Name: "get_count"},
    func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
        *mcp.CallToolResult, *CountOutput, error,  // ✓ pointer to struct
    ) {
        return nil, &CountOutput{Count: 123}, nil
    })
```

#### 3. Avoid jsonschema Tags

The SDK uses `google/jsonschema-go`, NOT `invopop/jsonschema`. The tag syntax is different:

```go
// ❌ BAD: Panics with "tag must not begin with 'WORD='"
type Input struct {
    AthleteID int `json:"athleteId" jsonschema:"description=Athlete ID"`
}

// ✓ GOOD: Use json tags only, put descriptions in tool Description field
type Input struct {
    AthleteID int    `json:"athleteId"`
    StartDate string `json:"startDate"`
    Limit     int    `json:"limit,omitempty"`  // omitempty = optional
}

mcp.AddTool(server, &mcp.Tool{
    Name:        "get_workouts",
    Description: "Get workouts. Requires athleteId, startDate (YYYY-MM-DD), endDate. Optional: limit",
}, handler)
```

#### 4. Go `any` fields break claude.ai/Desktop schema validation

The schema inferrer emits the boolean shorthand `true` for `any`-typed struct fields.
That is valid JSON Schema, but claude.ai and Claude Desktop only accept object-form
schemas and reject the ENTIRE tool list over a single `true` — the connector's tools
refresh fails with "Invalid input — tools[N].outputSchema.properties.<field>".
`addTool` in `mcp/tools.go` therefore pre-generates each output schema and rewrites
unrestricted subschemas to `{"type": ["null","boolean","number","string","array","object"]}`
(`sanitizeSchema`). `TestToolSchemasHaveNoBooleanSubschemas` guards this. When adding
fields, prefer concrete types; `any` is safe only because of this sanitizer.

#### Output Wrapper Convention

```go
// Pattern: {Resource}Output for all non-struct returns
type WorkoutsOutput struct { Workouts []api.WorkoutSummary `json:"workouts"` }
type WorkoutTypesOutput struct { WorkoutTypes []api.WorkoutType `json:"workoutTypes"` }
type EquipmentOutput struct { Equipment []api.Equipment `json:"equipment"` }
type EventsOutput struct { Events []api.RaceEvent `json:"events"` }
type AvailabilityOutput struct { Availability []api.Availability `json:"availability"` }
type CalendarNotesOutput struct { Notes []api.CalendarNote `json:"notes"` }
```

### Error Handling

The SDK handles errors automatically:
- Return a Go `error` from the handler → SDK returns error response to client
- The `*mcp.CallToolResult` can be `nil` in most cases (SDK constructs it from output)
- API errors propagate naturally through thin wrappers

---

## Critical Knowledge: TrainingPeaks Authentication

### The Challenge

TrainingPeaks is a Single Page Application (SPA) with complex auth:
1. Login form POST to `home.trainingpeaks.com/login`
2. Redirects to `app.trainingpeaks.com` (different origin)
3. SPA makes API calls to `tpapi.trainingpeaks.com` (third origin)
4. CORS prevents reading cross-origin response bodies

### Solution: Token Endpoint Response Capture

The token is captured from the TrainingPeaks token endpoint response via Chrome DevTools Protocol:

```go
// In session/session.go - simplified concept
chromedp.ListenTarget(ctx, func(ev any) {
    e, ok := ev.(*network.EventResponseReceived)
    if ok && strings.Contains(e.Response.URL, "tpapi.trainingpeaks.com/users/v3/token") {
        body := network.GetResponseBody(e.RequestID)
        // Parse token.access_token, token.refresh_token, token.expires_in
    }
})
```

### Key Auth Insights

| What | Detail |
|------|--------|
| Login URL | `https://home.trainingpeaks.com/login` |
| Uses username | NOT email address |
| Token location | `/users/v3/token` response body |
| API base | `https://tpapi.trainingpeaks.com` |
| User endpoint | `/users/v3/user` |

### What Didn't Work

1. **Long-running remote Chrome**: Higher memory use and operational complexity in Docker
2. **Puppeteer `response.text()`**: Cross-origin bodies not accessible
3. **Stealth plugins**: Over-engineered - TrainingPeaks doesn't need them

---

## Critical Knowledge: Matching the Real TrainingPeaks API

Our structs are a thin passthrough of TrainingPeaks JSON. The API is undocumented, so **every JSON key, field type, and endpoint path must be verified against a real captured response or a live probe — never guessed.** These have each caused silent data loss or crashes in production:

| Failure mode | Real example | Fix |
|--------------|--------------|-----|
| **Wrong JSON key** → field silently decodes to zero-value; unknown keys are dropped without error | detail-data laps are under `lapsStats`, not `lapStats`; equipment uses `type`/`actualDistance`, not `equipmentType`/`distance` | Match the exact key from a captured payload |
| **`int` field, decimal value** → hard unmarshal crash | `crankLengthMillimeters: 175.0`, strength `rpe: 7.5`, seconds like `elapsedTime: 2637.5` | Type it `*float64` (see rule below) |
| **Wrong endpoint / version** → 404 or empty | `get_peaks` used a nonexistent `/fitness/v1/.../peaks`; correct is `/personalrecord/v2/athletes/{id}/{sport}` | Probe the live endpoint before trusting it |
| **Retired endpoint** → 404 that looks like "no data" | `POST /workout-analysis/v1/analyze` was retired in 2026; the app now calls `/workout-analysis/v2/analyze/{summary,charts,laps}` | When a tool reports "no data" for a workout that clearly has data, re-probe the endpoint |

### Rule: numeric types

Type any TrainingPeaks **measurement or subjective** field as `*float64` — durations-in-seconds, distances, lengths, `rpe`/`feel`/`feeling`, power/HR/pace/cadence, crank length. Go's `encoding/json` renders a whole-number float (`5.0`) as `5`, so this is **cost-free** and immune to the decimal-crash. Reserve `int` only for genuine integers: IDs, enum codes, and counts.

### The `reference/` repo is NOT a universal oracle

`reference/` is a Python TrainingPeaks MCP we mine for API knowledge (see the `reference-repo-sync` memory). It is authoritative **only for endpoints it actually calls.** Before trusting it for a field/endpoint, `grep` it:

- It is silent on Go-only endpoints — e.g. `/detaildata` (laps, peak curves, samples) and the strength calendar list. It never hits them, so it cannot confirm their keys. The `lapsStats` bug survived precisely because there was no reference to check.
- Where it *does* hit the same endpoint (workouts v6, events, equipment, peaks, settings), field-by-field comparison **will** catch key/type/path drift — do that comparison.

### Verification workflow (do this, don't skip)

1. **Get a real payload** — call the live tool via MCP, or have the user paste the raw JSON for the endpoint (`GET https://tpapi.trainingpeaks.com/...`).
2. **Match keys/types exactly** against that payload.
3. **Empirically confirm endpoint discrepancies before "fixing" them.** A live probe once showed our v1 calendar-note range listing works fine despite the reference moving to v2 — "fixing" it would have broken a working call.
4. **Regression-test with the REAL key and shape.** A **self-authored fixture cannot catch a key-name bug** — it just certifies your assumption back to you (this is exactly how `lapStats` passed tests while being wrong). Copy real keys/values into the fixture.

---

## Testing

```bash
# Run all tests
go test ./...

# Run API tests only
go test ./api/...

# Start SSE server (in one terminal)
TP_USERNAME=test TP_PASSWORD=test OAUTH_CLIENT_ID=test-client OAUTH_PRIVATE_KEY="$(openssl genrsa 2048)" go run . sse

# Test OIDC discovery
curl http://localhost:8080/.well-known/openid-configuration

# Test protected resource metadata
curl http://localhost:8080/.well-known/oauth-protected-resource
```

**Note:** The `/sse` endpoint requires OAuth authentication. Use the OAuth flow to obtain a token before calling it. For stdio transport, no authentication is required.

## Common Tasks

### Adding a New Tool

Before adding a new tool, check whether the data already belongs to an existing TrainingPeaks endpoint/tool response. If a field such as `lapsStats` is already part of an existing API response like `get_workout_detail_data`, update that existing API type/tool schema/description instead of creating a duplicate tool. (See "Matching the Real TrainingPeaks API" above — verify the exact key from a real payload; a wrong key silently drops the data.)

1. For a 1:1 TrainingPeaks endpoint tool, add a method to the appropriate service in `api/`
2. Create input struct in `mcp/tools.go` (json tags only, no jsonschema)
3. If return is slice/primitive, create output wrapper struct
4. Add an `addTool(...)` call in the appropriate `register*Tools()` function
5. Update tool descriptions to mention required parameters
6. Name it `verb_[parent_]resource`: `get_`/`search_` for reads, a plain verb for writes (`create_`, `update_`,
   `delete_`, `add_`, `set_`, `schedule_`, `copy_`, `log_`), the parent first (`get_workout_comments`,
   `add_calendar_note_comment`), a plural resource for lists, and a `strength_` prefix for the rx/activity
   strength API (`get_strength_workout`, `get_strength_library_items`). A write mirrors its read's name
   (`get_metrics`/`log_metrics`, `get_workout_private_note`/`set_workout_private_note`)

For a write tool, use `addWriteTool` in `mcp/write_tools.go` with honest hints, and say in the description when
repeating the call creates a duplicate. A write that replaces a whole TrainingPeaks document (read-modify-write,
e.g. `CalendarService.UpdateNote`) must GET the document as a raw `map[string]any` and change only the given
keys: our typed read structs drop unknown fields, and writing one back would erase them. Writes often answer
204 with no body; the HTTP client treats that as success.

For composed/convenience tools that combine multiple existing API calls (for example, a weekly summary combining workouts and performance data), keep the composition in the MCP layer. The `api/` package should reflect real TrainingPeaks endpoints rather than synthetic aggregates.

### Modifying Existing Tools

1. Keep endpoint/tool boundaries aligned. When exposing newly discovered fields from an existing API response, modify the existing tool rather than adding a new one.
2. MCP layer (`mcp/tools.go`) should only change if:
   - Input/output schema changes
   - Tool name/description changes
3. Business logic changes for a real endpoint go in `api/`; MCP-only composed tools may keep small aggregation logic in `mcp/`

### Data Fidelity

MCP tools must report TrainingPeaks data as returned by TrainingPeaks. Do not estimate, infer, or synthesize missing values for metrics such as CTL, ATL, TSB, TSS, IF, pace, power, or heart rate. If TrainingPeaks omits a field or returns `null`/`NaN`, expose it as unavailable and preserve enough raw/diagnostic context to understand what the API returned.

### Adding HTTP Endpoints

Add new endpoints in `server/server.go` inside the `NewServer()` function:

```go
// Register endpoints
mux := http.NewServeMux()
mux.Handle("/sse", handler)
mux.HandleFunc("/health", healthHandler)  // Add new endpoints here
```

## File Locations

| What | Where |
|------|-------|
| Entry point | `main.go` |
| HTTP server | `server/server.go` |
| OIDC provider | `oauth/oauth.go` |
| MCP server | `mcp/server.go` |
| Tool handlers | `mcp/tools.go` |
| API client | `api/api.go` |
| Domain types | Next to their service, e.g. `api/workouts.go` |
| Session | `session/session.go` |

## Dependencies

Key dependencies from `go.mod`:
- `github.com/modelcontextprotocol/go-sdk` - MCP protocol
- `github.com/luikyv/go-oidc` - OIDC provider (OAuth 2.0 with PKCE)
- `github.com/chromedp/chromedp` - Browser automation for TrainingPeaks auth

## Out of Scope (Not Implemented)

- File downloads (`download_fit_file`, `download_attachment`) - requires binary handling
- FIT file parsing - would need FIT parser library

## API Endpoints Reference

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/users/v3/token` | GET | Returns access_token, refresh_token |
| `/users/v3/user` | GET | Returns user info with athleteId |
| `/fitness/v6/athletes/{id}/workouts/{start}/{end}` | GET | Workouts in date range |
| `/fitness/v1/athletes/{id}/reporting/performancedata/{start}/{end}` | POST | CTL/ATL/TSB metrics |
