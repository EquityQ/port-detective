## What changed

<!-- Describe the user-visible behavior and the reason for this change. -->

## Validation

- [ ] `python scripts/run_checks.py` (or targeted Go / Python / Node.js checks)
- [ ] `go test -race ./...` and `gofmt` clean

## Review checklist

- [ ] The change follows the architecture boundaries in `CONTRIBUTING.md`.
- [ ] MCP mode keeps stdout reserved for JSON-RPC and sends diagnostics to stderr.
- [ ] User-facing documentation and release notes were updated when needed.
- [ ] Tests and logs contain no secrets or private host data.

## Compatibility or risk

<!-- Mention platform-specific behavior, migrations, breaking changes, or residual risk. -->
