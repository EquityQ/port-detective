# Contributing

Read the [Code of Conduct](CODE_OF_CONDUCT.md) and [API Reference](docs/API_REFERENCE.md) before contributing.

## Repository Layout

```text
├── main.go                 # port-detective CLI entry point
├── cmd/pdv/main.go         # pdv short-name CLI entry point
├── internal/
│   ├── core/               # Port probing, scanning, preview tokens, safe termination, workflows
│   ├── fingerprint/        # Multi-language project & framework detection
│   ├── cli/                # Cobra CLI commands, help normalization, terminal rendering
│   ├── mcpserver/          # MCP Stdio server wrapping internal/core
│   ├── updater/            # SHA-256-verified self-updater
│   └── version/            # Build version injected via ldflags
├── python/                 # Python SDK (PyPI: port-detective)
├── npm/port-detective/     # Node.js client & CLI wrapper (npm: port-detective)
├── docs/API_REFERENCE.md   # Stable CLI, JSON, and MCP contract
├── scripts/                # Quality, API-parity, MCP, SDK-integration, release & shim scripts
└── testdata/sdk-cli/       # Fixture CLI binary used by Python/Node SDK tests
```

## Architecture Rules

1. `internal/core` must not import Cobra or MCP packages.
2. MCP stdout is reserved for JSON-RPC; diagnostics go to stderr.
3. Cross-platform probes use `gopsutil/v3` and the Go standard library (no shelling out to `netstat`, `lsof`, or `kill`).
4. Permission-limited process metadata must degrade gracefully.

## Local Checks

Requirements: Go 1.25.5+, Python 3.9+, and Node.js 22+ when changing the SDKs.

Run the unified verification suite:

```bash
python scripts/run_checks.py
```

Or run individual checks:

```bash
go build ./...
go test -race ./...
go vet ./...
gofmt -l .
python scripts/verify_api_reference.py
python scripts/verify_mcp.py
python -m unittest discover -s python/tests -v
npm test --prefix npm/port-detective
```

Use disposable local listeners for process-action tests.

## Commits and Pull Requests

Use [Conventional Commits](https://www.conventionalcommits.org/) (e.g. `fix(cli): preserve JSON output`).
Note compatibility impact when changing CLI flags, JSON fields, MCP tools, or CI/release workflows.
