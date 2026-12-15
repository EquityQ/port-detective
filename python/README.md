# port-detective Python SDK

Lightweight subprocess client for the `port-detective` CLI with synchronous, `asyncio`,
and typed (PEP 561 `py.typed`) APIs for Windows, macOS, and Linux (Python 3.9+).

## Install

```bash
python -m pip install port-detective==1.7.1
```

Source development (from repository root):

```bash
python -m pip install ./python
go build -o port-detective .   # Windows: -o port-detective.exe
```

### CLI Resolution and Offline Use

The SDK resolves the CLI in order: explicit `binary_path`, `PORT_DETECTIVE_BIN`, `PATH`,
and local checkout binaries. SDK `1.7.x` requires a `1.7.x` CLI (including `1.7.0-dev`);
incompatible binaries raise `PortDetectiveVersionError`.

If no CLI is found, the first call downloads the matching GitHub Release archive, verifies
its SHA-256 checksum, and caches it under the user cache directory (once). Control bootstrap
via `PORT_DETECTIVE_AUTO_DOWNLOAD=0`, `PORT_DETECTIVE_CACHE_DIR`, `download_cli()`, or:

```bash
python -m port_detective install   # pre-download and print cached binary path
python -m port_detective doctor    # diagnose resolved CLI and local visibility
```

For offline hosts, run `python -m port_detective install --destination /path/to/cache` on a
matching online machine, transfer that directory, and set `PORT_DETECTIVE_CACHE_DIR` (or set
`PORT_DETECTIVE_BIN` with `PORT_DETECTIVE_AUTO_DOWNLOAD=0`).

## Quickstart

```python
from port_detective import (
    inspect_port,
    scan_ports,
    free_port,
    clean_project,
    clean_project_result,
    wait_for_port,
    find_free_port,
    doctor,
)

diag = inspect_port(8080)
udp = inspect_port(5353, protocol="udp")
occupied = scan_ports([3000, 5173, 8080])
web = scan_ports(preset="web")
preview = free_port(3000, dry_run=True)
cleaned = clean_project_result(path="/workspace/my-app", ports=[3000, 8080], dry_run=True)
ready = wait_for_port(3000, state="open", wait_timeout=10.0)
free = find_free_port(port_from=3000, port_to=3100)
report = doctor()
```

### Async API

Every function has an `async_*` counterpart (`async_inspect_port`, `async_scan_ports`,
`async_free_port`, `async_clean_project`, `async_clean_project_result`, `async_wait_for_port`,
`async_find_free_port`, `async_doctor`):

```python
import asyncio
from port_detective import async_inspect_port, async_scan_ports

async def main():
    diag, ports = await asyncio.gather(async_inspect_port(3000), async_scan_ports())
    print(diag.status, len(ports))

asyncio.run(main())
```

### Behavior and Safety

- **Dry-run default**: `free_port` and `clean_project*` default to `dry_run=True`. Pass
  `dry_run=False` (and optionally `preview_id=preview.preview_id`) only after reviewing targets.
- **Fail-closed port selection**: `scan_ports(ports=[])` and `clean_project(ports=[])` raise
  `ValueError` rather than widening to defaults or all listeners; omit `ports` or pass `None` for defaults.
- **Timeouts**: All calls accept `timeout` in seconds, shared across CLI version checks and execution.
- **Project scoping**: `clean_project(path=...)` resolves upward to the nearest supported project
  manifest without changing the Python process working directory.

## Models

`PortDiagnostic`, `ProjectInfo`, `KillResult`, `CleanResult`, `FreePortResult`, and `DoctorReport`.

See the [API Reference](https://github.com/EquityQ/port-detective/blob/main/docs/API_REFERENCE.md)
for full CLI, JSON, MCP, and project-manifest contracts.

## License

MIT.
