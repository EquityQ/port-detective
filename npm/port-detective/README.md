# port-detective Node.js Client

Minimal-dependency Node.js client (Node.js 22+) for `port-detective` with synchronous,
Promise, and TypeScript (`index.d.ts`) APIs. Published packages bundle the matching
platform CLI binary for Windows, macOS, and Linux (x64/arm64).

## Install

```bash
npm install port-detective@1.7.1
```

Exposes both `port-detective` and `pdv` binaries:

```bash
npx --no-install port-detective check 3000
npx --no-install pdv c 3000
npx --no-install pdv ?
```

Source development (from repository root):

```bash
npm install ./npm/port-detective
go build -o port-detective .   # Windows: -o port-detective.exe
```

Set `PORT_DETECTIVE_BIN` to the built binary path when developing from a source checkout.
Resolution order: `binaryPath` option, `PORT_DETECTIVE_BIN`, bundled platform package, then `PATH`.
SDK `1.7.x` requires a `1.7.x` CLI (including `1.7.0-dev`); incompatible versions throw
`PortDetectiveVersionError`.

## Usage

```js
const {
  inspectPort,
  scanPorts,
  freePort,
  cleanProjectResult,
  waitForPort,
  findFreePort,
  doctor,
  asyncInspectPort,
} = require("port-detective");

const diag = inspectPort(3000);
const udp = inspectPort(5353, { protocol: "udp" });
const occupied = scanPorts([3000, 8080]);
const web = scanPorts(undefined, { preset: "web" });
const preview = freePort(3000); // dryRun defaults to true
const cleaned = cleanProjectResult({ projectPath: "/workspace/my-app", ports: [3000, 8080] });
const ready = waitForPort(3000, { state: "open", waitTimeout: 10_000 });
const free = findFreePort({ from: 3000, to: 3100 });
const report = doctor();

async function checkAsync() {
  return asyncInspectPort(3000);
}
```

### Behavior and Safety

- **Async API**: `asyncInspectPort`, `asyncScanPorts`, `asyncFreePort`, `asyncCleanProject`,
  `asyncCleanProjectResult`, `asyncWaitForPort`, `asyncFindFreePort`, and `asyncDoctor`
  accept an `AbortSignal` and share their timeout budget across version check and execution.
- **Dry-run default**: Process actions default to `dryRun: true`. Pass `{ dryRun: false }`
  (and optionally `{ previewId }`) only after reviewing the target.
- **Fail-closed port selection**: `scanPorts([])` and `cleanProject({ ports: [] })` throw
  `TypeError` rather than widening to defaults or all listeners; omit `ports` or pass
  `undefined`/`null` for defaults.
- **Project scoping**: `projectPath` (or `cwd`) resolves upward to the nearest supported
  project manifest; unrelated nested projects are excluded.

See the [API Reference](https://github.com/EquityQ/port-detective/blob/main/docs/API_REFERENCE.md)
for full CLI, JSON, MCP, and project-manifest contracts.

## License

MIT.
