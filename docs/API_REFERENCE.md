# CLI and MCP API Reference

Contract revision: **v1.7.0**. Published CLI and SDK packages share the same
`major.minor` compatibility line (`1.7.x` SDK requires `1.7.x` CLI).

## CLI

Every command works as `port-detective` or `pdv` (via npm, `cmd/pdv`, and release archive shims).
Bare invocation or `?`, `/?`, `-?`, `？`, `/h`, `/help`, `-h`, `--help`, `help` prints the command
overview; pass `?` before or after any subcommand (e.g. `pdv check ?`) for command help.

The global `--json` flag may appear before or after a subcommand.

### Commands

| Command | Aliases | Behavior |
| --- | --- | --- |
| `check <port>` | `c`, `chk` | Inspect TCP or UDP port `1-65535`; returns one `PortDiagnostic` (with `bind_addresses`), or NDJSON stream with `--watch --json`. |
| `scan` | `s`, `ls` | Scan `DefaultDevPorts`, `--ports`, or `--preset` over TCP (default) or UDP (`--protocol udp`); returns occupied ports as sorted `PortDiagnostic[]`. |
| `kill <port>` | `k` | Terminate a port owner. Prompts by default; `--dry-run` previews and emits `preview_id`; `--yes` skips prompt (required for destructive `--json`); `--preview-id` binds execution to the previewed snapshot. |
| `clean` | `cl` | Discover visible TCP listeners matching the resolved project (`--ports` narrows scope; blank `--ports` is rejected). Prompts before acting; `--dry-run` previews; destructive `--json` requires `--yes`; supports `--envelope` and `--preview-id`. |
| `wait <port>` | `w` | Poll until `--state` (`open` or `free`) matches or `--timeout` expires. Open TCP does not imply app readiness; `--state free` never accepts `undetermined`. |
| `find-free` | `ff`, `free` | Return a bindable TCP loopback port snapshot in `--from`..`--to` (not a reservation). |
| `doctor` | `doc` | Report CLI version, binary path, OS/arch, working directory, and temporary-listener visibility with hints. |
| `update` | `up` | Check (`--check`/`--dry-run`) or SHA-256-verify and atomically replace a standalone CLI binary (`--yes` required for non-preview `--json`; refuses managed npm/Python installs unless `--force`). |
| `mcp` | — | Start the Stdio MCP server (`JSON-RPC` on stdout only; diagnostics on stderr). |
| `completion <shell>` | `comp` | Output Bash, Zsh, Fish, or PowerShell completions for both `port-detective` and `pdv`. |

### Flags

| Flag | Meaning |
| --- | --- |
| `--json` | Emit JSON (`check --watch` emits one compact JSON object per line / NDJSON). |
| `--version` | Print build version. |
| `--dry-run` | Preview process or update actions without applying changes. |
| `--yes` | Skip interactive confirmation (required for destructive `--json` actions). |
| `--ports` | Comma-separated ports or inclusive ranges for `scan`/`clean` (e.g. `3000-3005,8080`); sorted and deduplicated. |
| `--protocol` | Transport protocol for `check`, `scan`, and `kill`: `tcp` (default) or `udp`. |
| `--preset` | Built-in (`web`, `python`, `database`) or opt-in `project` preset for `scan`; mutually exclusive with `--ports`. |
| `--project` | Existing project directory for `clean` or `scan --preset project` (defaults to current directory). |
| `--envelope` | Wrap `clean --json` output with `cwd`, `scope`, `dry_run`, `count`, `cleaned`, and `preview_id`. |
| `--watch` | Repeat `check` until interrupted. |
| `--interval` | Positive poll duration for `check --watch` (default `1s`) and `wait` (default `250ms`). |
| `--state` | Target state for `wait`: `open` (default) or `free`. |
| `--timeout` | Positive deadline for `wait` (default `30s`) or `update`. |
| `--from` / `--to` | Inclusive port range for `find-free` within `1-65535` (default `3000-3100`). |
| `--preview-id` | Token from a prior preview binding execution to the exact process snapshot. CLI tokens use a 24h user-scoped key file (`PORT_DETECTIVE_PREVIEW_KEY_FILE`); MCP uses an in-memory per-server key. |
| `--check` | Check GitHub Releases for a newer CLI version without downloading. |
| `--force` | Reinstall even if up to date, or bypass managed-install protection in `update`. |
| `--to-version` | Target an explicit `X.Y.Z` release in `update`. |

### Resolution and Safety Rules

- **Project presets**: `.port-detective.json` (`{"ports": "3000-3005,8081"}`) at the resolved project root is loaded only with `scan --preset project`; plain `scan` never reads config implicitly.
- **Project matching**: Resolves upward to the nearest manifest (`package.json`, `go.mod`, `pyproject.toml`, `requirements.txt`, `Cargo.toml`, `pom.xml`, `build.gradle`, `build.gradle.kts`, `Gemfile`, `composer.json`, `deno.json`, `deno.jsonc`, `bunfig.toml`, or `*.csproj`), or keeps the given directory if none is found. Unrelated nested projects are excluded.
- **Safe termination**: Process identity and ownership are revalidated immediately before termination; multi-port processes are terminated once; PID 0 and 1 are never eligible; discovery is scoped to the current host/network namespace.

## JSON Output and Exit Codes

Success payloads go to stdout. With `--json`, errors go to stderr as
`{"error":{"code":"timeout","message":"...","exit_status":3}}` so stdout stays valid JSON/NDJSON.
`clean` may emit partial results before reporting an aggregate error; always check the exit status.

| Exit status | Meaning |
| --- | --- |
| `0` | Success (including declined interactive confirmation). |
| `1` | Operation failed. |
| `2` | Invalid arguments or missing `--yes` for destructive JSON action. |
| `3` | `wait` timeout expired. |
| `4` | No free loopback port in candidate range. |
| `5` | `doctor` completed with visibility limitations (`degraded`). |
| `6` | `--preview-id` rejected (malformed, expired, or mismatched target). |
| `130` | Context canceled (e.g. interrupted `--watch`). |

### `PortDiagnostic` Schema

```json
{
  "port": 8080,
  "is_open": true,
  "protocol": "tcp",
  "pid": 1234,
  "process_name": "node",
  "cmdline": "node server.js",
  "memory_mb": 42.5,
  "cpu_percent": 1.2,
  "status": "occupied",
  "project": {
    "name": "example-app",
    "framework": "Express",
    "path": "/workspace/example-app",
    "version": "1.0.0"
  },
  "bind_addresses": ["127.0.0.1"],
  "listener_table_missing": true,
  "post_action_status": "released"
}
```

- `status`: `occupied`, `free`, `permission_required`, or `undetermined`. Process fields may be empty/zero when OS access is denied; `cpu_percent` is a single-sample instantaneous snapshot.
- `bind_addresses`: unique local IP addresses observed in the OS socket table.
- `listener_table_missing`: present only when the OS TCP listener table was unreadable. A closed loopback probe then reports `undetermined` (never `free`), and `scan` emits a warning on stderr without changing its JSON array shape. Default `clean` fails explicitly when the listener table is unavailable.
- `post_action_status`: present on destructive results (`released`, `release_unverified`, `not_attempted`). The diagnostic itself preserves the pre-action snapshot (`pre_action_diagnostic` in `kill --json` / `free_port`, with deprecated alias `diagnostic`).

## MCP Tools

Start with `port-detective mcp`. Stdout is exclusively `JSON-RPC`; diagnostics go to stderr.

| Tool | Inputs | Behavior and Safety |
| --- | --- | --- |
| `inspect_port` | `port` (required `1-65535`), `protocol` (`"tcp"` default or `"udp"`) | Read-only `PortDiagnostic` including `bind_addresses`. |
| `scan_dev_ports` | `ports` (optional, e.g. `"3000-3005,8080"`), `preset` (`"web"`, `"python"`, `"database"`, `"project"`), `project_path`, `protocol` | Read-only occupied-port array; omits both `ports` and `preset` to scan `DefaultDevPorts`. Mutually exclusive; explicitly blank values error. |
| `free_port` | `port` (required), `dry_run` (default `true`), `preview_id`, `protocol` | `dry_run=true` returns snapshot + `preview_id`. `dry_run=false` requires that `preview_id`. |
| `clean_current_project` | `project_path`, `ports`, `dry_run` (default `true`), `preview_id` | Matches listeners to the selected project. Returns `cwd`, `scope`, `dry_run`, `count`, `targets`, `cleaned`. Blank `ports` errors; `dry_run=false` requires `preview_id`. |
| `find_free_port` | `from` (default `3000`), `to` (default `3100`) | Read-only loopback TCP bindability check (`reserved: false`). |
| `wait_for_port` | `port` (required), `state` (`"open"` default or `"free"`), `timeout_ms` (`30000`), `interval_ms` (`250`), `protocol` | Read-only polling until state matches or timeout expires. |
| `doctor` | `project_path` (optional) | Read-only runtime and listener-visibility report (`DoctorReport`). |

## Core API and Compatibility

- **Frozen Go core**: `PortDiagnostic`, `DefaultDevPorts`, `InspectPort`, `ScanPortsConcurrent`, and `KillPortProcess` remain signature-stable; additive helpers (`core.Inspector`, protocol/workflow/preview functions) extend `internal/core` without breaking existing signatures.
- **Verification**: CLI/MCP contracts and cross-language `PortDiagnostic` parity (`internal/core`, `python/port_detective/models.py`, `npm/port-detective/index.d.ts`) are verified by `scripts/verify_api_reference.py` and `scripts/verify_mcp.py`.
- **Fail-closed safety rules (since v1.3.0)**:
  - MCP `free_port` and `clean_current_project` require a valid `preview_id` from a prior dry run when `dry_run=false`.
  - Python and Node.js SDKs reject explicitly empty port lists (`ports=[]` / `[]`) with `ValueError` / `TypeError`; omit the argument or pass `None` / `undefined` for defaults.
