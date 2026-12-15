# port-detective

Cross-platform CLI, MCP server, and Python/Node.js SDKs for inspecting local TCP/UDP ports,
identifying owning processes and project frameworks, and cleaning project-scoped listeners safely.

> **Latest release:** `v1.7.1` on [GitHub](https://github.com/EquityQ/port-detective/releases/tag/v1.7.1),
> [PyPI](https://pypi.org/project/port-detective/1.7.1/), and [npm](https://www.npmjs.com/package/port-detective/v/1.7.1).

## Quick Start

Run immediately with Node.js 22+ (no Go toolchain required):

```bash
npx --yes --package=port-detective@1.7.1 port-detective check 3000
```

Or install globally:

```bash
npm install -g port-detective@1.7.1

port-detective check 3000
port-detective scan --ports 3000,5173,8080
port-detective kill 3000 --dry-run
port-detective clean --dry-run
```

Every command also works through the short alias `pdv` and subcommand aliases
(`c`/`chk`, `s`/`ls`, `k`, `cl`, `w`, `ff`/`free`, `doc`, `up`, `comp`). Run `pdv` or
`pdv ?` (`/?`, `-?`) for the command overview, or `pdv <cmd> ?` for command help:

```bash
pdv                  # list commands and short aliases
pdv c 3000           # port-detective check 3000
pdv s                # port-detective scan
pdv k 3000 --dry-run # port-detective kill 3000 --dry-run
```

Use `--json` for machine-readable output. Interactive `kill` and `clean` ask for
confirmation by default (`--dry-run` previews without acting); destructive `--json`
commands require `--yes`:

```bash
port-detective kill 3000 --json --yes
port-detective clean --json --yes
```

### Build from Source

Requires Go 1.25.5+:

```bash
git clone https://github.com/EquityQ/port-detective.git
cd port-detective
go build -o port-detective .          # Windows: go build -o port-detective.exe .
go build -o pdv ./cmd/pdv             # optional short-name binary
go test -race ./...
```

## Workflows

```bash
port-detective check 5353 --protocol udp
port-detective scan --ports 3000-3005,8080
port-detective scan --preset web
port-detective scan --preset project --project /path/to/project
port-detective kill 5353 --protocol udp --dry-run
port-detective clean --project /path/to/project --ports 3000-3010 --json --envelope --dry-run
port-detective wait 3000 --state open --timeout 30s
port-detective check 3000 --watch --interval 1s
port-detective find-free --from 3000 --to 3100
port-detective doctor
port-detective update --check
```

`clean` matches visible TCP listeners to the resolved project root (nearest supported manifest).
`wait` checks port occupancy rather than application readiness; `find-free` returns a snapshot,
not a reservation. See [API Reference](docs/API_REFERENCE.md) for all flags, JSON schemas,
exit codes, and safety rules.

## MCP Server (AI Agents)

Run the local Stdio MCP server via npm (Node.js 22+, no Go build needed). Add to your
AI client's MCP configuration:

macOS / Linux:

```json
{
  "mcpServers": {
    "port-detective": {
      "command": "npx",
      "args": ["--yes", "--package=port-detective@1.7.1", "port-detective", "mcp"]
    }
  }
}
```

Windows:

```json
{
  "mcpServers": {
    "port-detective": {
      "command": "cmd.exe",
      "args": ["/d", "/s", "/c", "npx --yes --package=port-detective@1.7.1 port-detective mcp"]
    }
  }
}
```

Tools exposed: `inspect_port`, `scan_dev_ports`, `free_port`, `clean_current_project`,
`find_free_port`, `wait_for_port`, and `doctor`. Process actions default to `dry_run=true`
and return a short-lived `preview_id` bound to the observed process snapshot; executing with
`dry_run=false` requires that `preview_id`. Stdout is reserved strictly for JSON-RPC.

## SDKs

### Python (3.9+)

```bash
python -m pip install port-detective==1.7.1
```

```python
from port_detective import inspect_port, scan_ports

diag = inspect_port(3000)
occupied = scan_ports([3000, 8080])
```

Automatically resolves a compatible `1.7.x` CLI or downloads and SHA-256-verifies the
matching release binary on first use. See [Python SDK guide](python/README.md).

### Node.js (22+)

```bash
npm install port-detective@1.7.1
```

```js
const { inspectPort, scanPorts } = require("port-detective");

const diag = inspectPort(3000);
const occupied = scanPorts([3000, 8080]);
```

Bundles the matching platform CLI binary (Windows/macOS/Linux on x64/arm64) with sync,
Promise, and TypeScript APIs. See [Node.js client guide](npm/port-detective/README.md).

## Safety and Platform Notes

- Review `--dry-run` output before passing `--yes` or `dry_run=false`.
- `clean` targets processes matched to the resolved project path; it does not judge whether a process is orphaned.
- Process metadata and termination are bounded by OS permissions, containers, WSL, and sandboxing.
- Shell completions for both `port-detective` and `pdv`: `port-detective completion <bash|zsh|fish|powershell>`.

## Documentation

- [API Reference (CLI, JSON, MCP)](docs/API_REFERENCE.md)
- [Python SDK](python/README.md) · [Node.js Client](npm/port-detective/README.md)
- [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Code of Conduct](CODE_OF_CONDUCT.md)

## License

MIT. See [LICENSE](LICENSE).
