# Security Policy

## Security considerations

The server runs on the machine of the person who starts it, or on a server they host themselves. It authenticates
to their TrainingPeaks account and acts on behalf of an AI client. The AI client counts as an untrusted caller,
and text returned from TrainingPeaks — such as workout descriptions, notes, and coach comments — counts as
untrusted input.

- The operator sets every trust-bearing option: the TrainingPeaks session cookie, `--read-only`, and (when
  self-hosting over HTTP) the OAuth/OIDC configuration and allowed callback URLs. No MCP tool argument can
  change them.
- The server never handles or stores a TrainingPeaks password and never launches a browser at runtime. It
  exchanges the renewable `Production_tpAuth` session cookie (provided via `trainingpeaks-mcp login` or
  `TP_AUTH_COOKIE`) over HTTPS for short-lived bearer tokens.
- Cached TrainingPeaks tokens/cookies (`SESSION_FILE`) and OAuth refresh grants (`OAUTH_FILE`) are written
  atomically with owner-only permissions (`0600`). OAuth refresh tokens are stored as SHA-256 digests, never in
  plaintext.
- `--read-only` omits every tool that can change TrainingPeaks data so clients cannot list or call them. Write
  tools carry MCP `destructiveHint` and `idempotentHint` annotations.
- Self-hosting over HTTP (`/mcp`) supports two authentication modes:
  - **Built-in OAuth 2.1 + PKCE (`S256`):** Access tokens are stateless RS256 JWTs signed and verified via
    `go-jose/v4`. Connecting a client requires entering a dedicated `OAUTH_PASSWORD` (independent of TrainingPeaks
    credentials) on `/authorize`, protected by a constant-time check, serialized failure delay, an `HttpOnly;
    SameSite=Lax` CSRF cookie, strict redirect URI matching, RFC 9207 `iss` parameters, and refresh-token family
    revocation on reuse detection.
  - **External OIDC / JWKS:** Setting `OIDC_ISSUER` disables the built-in OAuth endpoints and validates Bearer
    JWTs against the external identity provider using `coreos/go-oidc/v3`.

Prompt injection remains possible: a workout description or comment could attempt to steer an agent into calling
a write tool. Use `--read-only` when write access is not needed, and configure your MCP client to ask for
confirmation before write calls.

## Supported versions

Fixes go into the latest release only.

## Reporting a vulnerability

Do not open a public GitHub issue for a security vulnerability.

Use [GitHub's private vulnerability form](https://github.com/robinvdvleuten/trainingpeaks-mcp/security/advisories/new).

Include the affected code, its impact, and steps that reproduce the issue. Tell us whether and how to credit you.

We do not accept AI slop reports.

Keep the report private while we investigate and prepare a fix.
