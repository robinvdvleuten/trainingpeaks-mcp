# Contributing to TrainingPeaks MCP

Thanks for your interest in contributing!

## Prerequisites

- [Go](https://go.dev/dl/) (version pinned in `go.mod`)
- [mise](https://mise.jdx.dev/) (optional, recommended — installs the exact Go, Vale, and zizmor versions from `mise.toml`)

## Local Setup

Install the git hooks (`commit-msg` Conventional Commit linting via Vale and `pre-commit` GitHub Actions auditing via zizmor):

```bash
mise install
mise run setup
```

## Making Changes

1. Keep `api/` 1:1 with real TrainingPeaks endpoints (with zero MCP knowledge) and compose task-oriented tools in `mcp/`.
2. Type measurement and subjective numeric fields as `*float64` (TrainingPeaks frequently returns decimals like `175.0` or `7.5`).
3. Run the full check suite before opening a PR:

```bash
mise run check
```

This checks `gofmt`, runs `go test -race ./...`, and runs `govulncheck`.

## Working with HAR Contract Fixtures

Never commit raw `.har` files or real account PII (`captures/*.har` is git-ignored). When adding or updating API decoders from a local capture:

```bash
go run ./cmd/redact-har
```

Audit the generated `api/testdata/golden/*.json` files to confirm zero personal data, then verify `go test -race ./api/...` passes.

## Commit Messages

This repository uses [Conventional Commits](https://www.conventionalcommits.org/) enforced by Vale in `.githooks/commit-msg`.

Allowed scopes: `api`, `cli`, `deps`, `docker`, `mcp`, `oauth`, `server`, `session` (or omit the scope for cross-cutting changes).

Examples:
- `feat(api): add retry on transient 401`
- `fix(mcp): handle empty workout private notes`
- `docs: update self-hosting setup`
