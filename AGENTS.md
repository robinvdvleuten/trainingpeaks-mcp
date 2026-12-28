# AGENTS.md - TrainingPeaks MCP Server

This document provides context for AI agents working on this codebase.

## Project Overview

**TrainingPeaks MCP** is a Model Context Protocol (MCP) server that exposes TrainingPeaks fitness data to AI assistants (Claude, Cursor, ChatGPT, etc.). It exposes a consolidated, task-oriented set of read and write tools over stdio (local default) or Streamable HTTP (`/mcp`, for self-hosting). `--read-only` removes every write tool.

### Commits

Conventional Commits, linted by Vale (`.vale.ini`) in the `commit-msg` hook; the `pre-commit` hook audits workflows with zizmor when `.github/` changes. Run `mise run setup` once to install both. Scopes: `api`, `mcp`, `oauth`, `server`, `session`, `cli`, `docker`, or `deps`.

### Releases

release-please keeps a release PR open from commits on `main`. Merging tags the version and GoReleaser builds static binaries, archives, `.deb`/`.rpm`/`.apk`, the Homebrew cask, the distroless multi-arch image on `ghcr.io`, signatures, SBOMs, and updates `server.json` in the MCP registry. The binary version comes from `runtime/debug.ReadBuildInfo()` stamped by GoReleaser.

### Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.26+ (toolchain pinned in `go.mod`) |
| MCP SDK | `github.com/modelcontextprotocol/go-sdk` |
| Transport | Stdio (`stdio`, default); Streamable HTTP at `/mcp` (`http`) |
| Auth (HTTP) | Lightweight OAuth 2.1 + PKCE (`go-jose/v4`) or external OIDC/JWKS (`coreos/go-oidc/v3`) |
| Auth (TP) | Renewable `Production_tpAuth` cookie exchanged over HTTP (`/users/v3/token`), plus `login` helper CLI |
| Logging | `log/slog` to `os.Stderr` (never stdout, which carries stdio MCP frames) |

## Architecture

```
main.go                    # Entry point: Kong CLI (stdio, http, login, version)
├── cmd/redact-har/        # Redacts local HAR captures into PII-free api/testdata/golden/*.json
├── server/
│   └── server.go          # HTTP routes: /mcp (Bearer token), RFC 9728 metadata, /health, optional built-in OAuth at /
├── oauth/
│   ├── oauth.go           # Single-user OAuth 2.1 + PKCE server (SameSite CSRF cookie, RFC 9207 iss, RFC 7636)
│   ├── jwt.go             # RS256 JWT signing/verification & JWKS via go-jose/v4
│   ├── login.go           # Owner approval page at /authorize (dedicated OAUTH_PASSWORD)
│   ├── store.go           # File-backed SHA-256-hashed rotating refresh-token store with family reuse revocation
│   ├── external.go        # External OIDC/JWKS verifier powered by coreos/go-oidc/v3
│   └── key.go             # RSA PEM loader
├── mcp/
│   ├── server.go          # MCP server setup + BuildVersion() via debug.ReadBuildInfo
│   ├── schema.go          # Input schema enums + output schema sanitizer (no boolean subschemas for Claude)
│   ├── tools.go           # Consolidated task-oriented read tools + optional athleteId resolution
│   ├── write_tools.go     # Write tool registration, omitted in --read-only mode
│   ├── weekly_summary.go  # Composed get_weekly_summary tool
│   ├── zone_methods.go    # Cached (24h) get_zone_methods tool
│   └── exercises.go       # Strength exercise search ranking
├── api/                   # One file per TrainingPeaks service (1:1 with real endpoints)
│   ├── api.go             # Client and options
│   ├── http.go            # HTTP requests, 401 retry-once with token invalidation, cached GETs
│   ├── cache.go           # Thread-safe raw-JSON response TTL cache
│   ├── validate.go        # Athlete ID and YYYY-MM-DD (startDate <= endDate) validation
│   ├── raw.go             # Helpers for irregular JSON decoded into `any`
│   ├── contract_test.go   # Golden fixture + opt-in local HAR contract tests
│   └── testdata/golden/   # Committed PII-scrubbed real TrainingPeaks payloads
├── session/
│   ├── session.go         # Cookie-first TokenSource with early refresh, cookie rotation & Invalidate()
│   └── store.go           # Atomic 0600 session file persistence
└── internal/atomicfile/   # Atomic owner-only file writes
```

### Key Design Principles

1. **Separation of concerns**: `api/` mirrors real TrainingPeaks endpoints with zero MCP knowledge; `mcp/` exposes task-oriented tools (parallel fan-out, optional `athleteId`, progressive `include` flags); `server/` handles HTTP.
2. **Cookie-first, zero-browser runtime**: The server never launches Chrome. TrainingPeaks' `Production_tpAuth` cookie is exchanged via `GET /users/v3/token`, rotated cookies are persisted to `SESSION_FILE`, and 401 responses trigger one forced token invalidation + retry.
3. **Never reuse `TP_PASSWORD` for HTTP auth**: Built-in OAuth requires a dedicated `OAUTH_PASSWORD` (and external OIDC/JWKS mode skips built-in OAuth entirely).
4. **Non-blocking startup**: Both `stdio` and `http` start serving immediately and warm the TrainingPeaks token in the background.
5. **Derived fields on decode**: Fields computed from a payload (`WorkoutSummary.Sport`/`Targets`, `RaceEvent.DistanceKm`) are set in `UnmarshalJSON`.

## Critical Knowledge: MCP Go SDK & Schemas

1. **Output types must be structs** (or pointers to structs) — never raw primitives or slices.
2. **`jsonschema` field tags**: `google/jsonschema-go` uses plain description strings (`jsonschema:"Start date in YYYY-MM-DD format."`). Never prefix with `WORD=` (like `description=...`), which panics at startup.
3. **No boolean subschemas**: Go `any` fields produce boolean `true` subschemas that Claude Desktop rejects. `sanitizedSchemaFor` in `mcp/schema.go` rewrites them to object form, guarded by `TestToolSchemasHaveNoBooleanSubschemas`.

## Matching the Real TrainingPeaks API

Every JSON key, numeric type, and endpoint path must match real TrainingPeaks payloads:
- Type measurement and subjective numeric fields as `*float64` (`elapsedTime`, `rpe`, `crankLengthMillimeters`, power/HR/pace/cadence). Reserve `int` for genuine integers (IDs, enum codes, counts).
- Contract tests in `api/contract_test.go` validate decoders against `api/testdata/golden/*.json` in CI and against local `captures/trainingpeaks-readonly.har` when present. Re-run `go run ./cmd/redact-har` after capturing fresh HARs and verify zero PII before committing.
- Never fabricate or infer missing fitness/workout metrics; report TrainingPeaks values faithfully.

## Testing

```bash
# Run all tests with race detector
go test -race ./...

# Format check, tests, and vulnerability scan
mise run check
```
