# Security Policy

## Security considerations

The server runs on the machine of the person who starts it, or on a server they host themselves. It logs in to
their TrainingPeaks account and acts for an agent. The agent counts as an untrusted caller, and text in
TrainingPeaks, such as workout descriptions and comments from a coach, counts as untrusted input.

- The person sets every trust-bearing option: the account, `--read-only` and, when self-hosting, the OAuth client
  and its callback URLs. No tool argument can change them.
- The TrainingPeaks password comes from `TP_PASSWORD`. It goes only to the TrainingPeaks login page in a headless
  Chrome, and never into a tool result, a log or a file.
- The TrainingPeaks token and session cookie, and the OAuth grants when self-hosting, are cached in files that only
  their owner can read (`0600`).
- `--read-only` removes every tool that can change TrainingPeaks data, so the agent cannot call them. Tools that
  overwrite or remove data carry the MCP `destructiveHint`.
- Self-hosting: a client connects only after the person enters the TrainingPeaks password on the approval page.
  The client ID is not a secret, so this page is what keeps other people out. Wrong passwords are slowed down, and
  only the configured callback URLs receive tokens.

Prompt injection stays possible: a comment or a description can try to talk the agent into a change. Use
`--read-only` and a client that asks before a write. The README's [Self-hosting](README.md#self-hosting) section
covers the approval page.

## Supported versions

Fixes go into the latest release only.

## Reporting a vulnerability

Do not open a public GitHub issue for a security vulnerability.

Use [GitHub's private vulnerability form](https://github.com/robinvdvleuten/trainingpeaks-mcp/security/advisories/new).

Include the affected code, its impact, and steps that reproduce the issue. Tell us whether and how to credit you.

We do not accept AI slop reports.

Keep the report private while we investigate and prepare a fix.
