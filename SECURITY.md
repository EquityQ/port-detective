# Security Policy

## Supported Versions

Security fixes target the latest published release and `main`. Upgrade before reporting against an older release.

| Version | Security fixes |
| --- | --- |
| `1.7.x` | Supported |
| `main` | Supported |
| `< 1.7` | Unsupported |

## Reporting a Vulnerability

Report vulnerabilities through a [private GitHub Security Advisory](https://github.com/EquityQ/port-detective/security/advisories/new).
Do not open a public issue or include exploit details in pull requests. Include the affected
version, OS/architecture, install method, reproduction steps, and impact, with credentials
and private paths removed.

Release artifacts are published with SHA-256 checksums, Sigstore bundles, and build provenance.
Verify checksums and signatures before deploying release binaries in automation.

## Safety

`port-detective` inspects local process metadata and terminates processes only after explicit
confirmation (`--yes` or `dry_run=false` with a valid `preview_id`). Test termination only
against disposable local processes.
