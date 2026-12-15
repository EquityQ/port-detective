#!/usr/bin/env python3
"""Verify CLI/MCP API reference and SDK schemas against the Go implementation.

Optionally emits the extracted API inventory manifest with ``--emit-manifest``.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any


ROOT = Path(__file__).resolve().parents[1]
CLI_DIR = ROOT / "internal" / "cli"
CORE_DIR = ROOT / "internal" / "core"
MCP_DIR = ROOT / "internal" / "mcpserver"
REFERENCE = ROOT / "docs" / "API_REFERENCE.md"
PYTHON_MODELS = ROOT / "python" / "port_detective" / "models.py"
NODE_TYPES = ROOT / "npm" / "port-detective" / "index.d.ts"
NODE_INDEX = ROOT / "npm" / "port-detective" / "index.js"

SCHEMA_VERSION = 1
EXPECTED_CORE_TYPES = ("PortDiagnostic",)
EXPECTED_CORE_CONSTANTS = ("DefaultDevPorts",)
EXPECTED_CORE_FUNCTIONS = ("InspectPort", "ScanPortsConcurrent", "KillPortProcess")
REFERENCE_TERMS = ("JSON-RPC", "completion <shell>")


def fail(message: str) -> None:
    print(f"API reference drift: {message}", file=sys.stderr)
    raise SystemExit(1)


def relative(path: Path) -> str:
    return path.relative_to(ROOT).as_posix()


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def go_sources(directory: Path) -> list[Path]:
    return sorted(path for path in directory.glob("*.go") if not path.name.endswith("_test.go"))


def extract_cli() -> dict[str, list[dict[str, Any]]]:
    commands: dict[str, dict[str, Any]] = {}
    flags: dict[str, dict[str, Any]] = {}
    flag_pattern = (
        r'\b(?:PersistentFlags|Flags)\(\)\.'
        r'(?:StringVar|StringVarP|BoolVar|BoolVarP|IntVar|IntVarP|'
        r'Float64Var|Float64VarP|DurationVar|DurationVarP)\(\s*&?[\w.]+,\s*"([a-z][a-z0-9-]*)"'
    )

    for path in go_sources(CLI_DIR):
        source = read(path)
        source_name = relative(path)
        for match in re.finditer(r'(?m)^\s*Use:\s*"([^"]+)"', source):
            use = match.group(1)
            name = use.split(maxsplit=1)[0]
            if name == "port-detective" or not re.fullmatch(r"[a-z][a-z0-9-]*", name):
                continue
            commands[name] = {"name": name, "use": use, "source": source_name}
        for match in re.finditer(flag_pattern, source):
            name = match.group(1)
            flags[name] = {"name": name, "source": source_name}

    return {
        "commands": [commands[name] for name in sorted(commands)],
        "flags": [flags[name] for name in sorted(flags)],
    }


def extract_mcp() -> list[dict[str, Any]]:
    tools: list[dict[str, Any]] = []
    function_pattern = re.compile(r"(?m)^func\s+(\w+Tool)\(\)\s+mcp\.Tool\s*\{")
    for path in go_sources(MCP_DIR):
        source = read(path)
        source_name = relative(path)
        matches = list(function_pattern.finditer(source))
        for index, match in enumerate(matches):
            end = matches[index + 1].start() if index + 1 < len(matches) else len(source)
            body = source[match.start() : end]
            tool_match = re.search(r'mcp\.NewTool\("([a-z][a-z0-9_]*)"', body)
            if tool_match is None:
                continue
            arguments = sorted(
                {
                    argument
                    for argument in re.findall(
                        r'mcp\.With(?:Number|String|Boolean)\("([a-z][a-z0-9_]*)"',
                        body,
                    )
                }
            )
            tools.append(
                {
                    "name": tool_match.group(1),
                    "source": source_name,
                    "arguments": arguments,
                }
            )
    return sorted(tools, key=lambda tool: tool["name"])


def extract_diagnostic_fields(source: str) -> list[str]:
    match = re.search(r"type\s+PortDiagnostic\s+struct\s*\{(.*?)\n\}", source, flags=re.DOTALL)
    if match is None:
        return []
    fields: list[str] = []
    for tag in re.findall(r'`json:"([a-z][a-z0-9_]*)(?:,[^"]*)?"`', match.group(1)):
        if tag not in fields:
            fields.append(tag)
    return fields


def extract_core() -> dict[str, list[str]]:
    source = "\n".join(read(path) for path in go_sources(CORE_DIR))

    def declared(pattern: str, names: tuple[str, ...]) -> list[str]:
        return [name for name in names if re.search(pattern.format(name=re.escape(name)), source)]

    return {
        "types": declared(r"\btype\s+{name}\s+struct\b", EXPECTED_CORE_TYPES),
        "constants": declared(r"\b(?:var|const)\s+{name}\b", EXPECTED_CORE_CONSTANTS),
        "functions": declared(r"\bfunc\s+{name}\s*\(", EXPECTED_CORE_FUNCTIONS),
        "diagnostic_fields": extract_diagnostic_fields(source),
    }


def build_manifest() -> dict[str, Any]:
    cli = extract_cli()
    mcp = extract_mcp()
    core = extract_core()
    missing_core = {
        category: sorted(set(expected) - set(core[category]))
        for category, expected in (
            ("types", EXPECTED_CORE_TYPES),
            ("constants", EXPECTED_CORE_CONSTANTS),
            ("functions", EXPECTED_CORE_FUNCTIONS),
        )
    }
    missing_core = {category: names for category, names in missing_core.items() if names}
    if missing_core:
        raise ValueError(f"frozen core API declarations are missing: {missing_core}")

    return {
        "schema_version": SCHEMA_VERSION,
        "generator": "scripts/verify_api_reference.py",
        "source_files": [
            *(relative(path) for path in go_sources(CLI_DIR)),
            *(relative(path) for path in go_sources(CORE_DIR)),
            *(relative(path) for path in go_sources(MCP_DIR)),
        ],
        "cli": cli,
        "mcp": {"source": relative(MCP_DIR), "tools": mcp},
        "core": core,
        "reference_terms": list(REFERENCE_TERMS),
    }


def render_markdown(manifest: dict[str, Any]) -> str:
    lines = [
        "# Generated API Inventory",
        "",
        "Generated from the CLI, core, and MCP implementation. See",
        "[API_REFERENCE.md](API_REFERENCE.md) for behavior, result shapes, and safety rules.",
        "",
        "## CLI commands",
        "",
        "| Command | Syntax | Source |",
        "| --- | --- | --- |",
    ]
    for command in manifest["cli"]["commands"]:
        syntax = command["use"].replace("|", "\\|")
        lines.append(f"| `{command['name']}` | `{syntax}` | `{command['source']}` |")

    lines.extend(["", "## CLI flags", "", "| Flag | Source |", "| --- | --- |"])
    for flag in manifest["cli"]["flags"]:
        lines.append(f"| `--{flag['name']}` | `{flag['source']}` |")

    lines.extend(["", "## MCP tools", "", "| Tool | Arguments | Source |", "| --- | --- | --- |"])
    for tool in manifest["mcp"]["tools"]:
        arguments = ", ".join(f"`{argument}`" for argument in tool["arguments"]) or "None"
        lines.append(f"| `{tool['name']}` | {arguments} | `{tool['source']}` |")

    core = manifest["core"]
    lines.extend(
        [
            "",
            "## Core API",
            "",
            "| Kind | Names |",
            "| --- | --- |",
            f"| Types | {', '.join(f'`{name}`' for name in core['types'])} |",
            f"| Values | {', '.join(f'`{name}`' for name in core['constants'])} |",
            f"| Functions | {', '.join(f'`{name}`' for name in core['functions'])} |",
            "",
        ]
    )
    return "\n".join(lines)


def require_tokens(document: str, tokens: set[str], label: str) -> None:
    missing = sorted(token for token in tokens if token not in document)
    if missing:
        fail(f"{label} missing {', '.join(missing)}")


def verify_sdk_schema_parity(diagnostic_fields: list[str]) -> None:
    if not diagnostic_fields:
        fail("could not extract PortDiagnostic JSON fields from internal/core")

    py_source = read(PYTHON_MODELS)
    py_match = re.search(r"class\s+PortDiagnostic:.*?(?=\n@dataclass|\Z)", py_source, flags=re.DOTALL)
    if py_match is None:
        fail("PortDiagnostic dataclass not found in python/port_detective/models.py")
    py_block = py_match.group(0)
    missing_py = [f for f in diagnostic_fields if not re.search(rf"(?m)^\s+{re.escape(f)}\s*:", py_block)]
    if missing_py:
        fail(f"Python PortDiagnostic missing fields: {', '.join(missing_py)}")

    ts_source = read(NODE_TYPES)
    ts_match = re.search(r"export\s+interface\s+PortDiagnostic\s*\{(.*?)\n\}", ts_source, flags=re.DOTALL)
    if ts_match is None:
        fail("PortDiagnostic interface not found in npm/port-detective/index.d.ts")
    ts_block = ts_match.group(1)
    missing_ts = [f for f in diagnostic_fields if not re.search(rf"(?m)^\s+{re.escape(f)}\??\s*:", ts_block)]
    if missing_ts:
        fail(f"TypeScript PortDiagnostic missing fields: {', '.join(missing_ts)}")

    js_source = read(NODE_INDEX)
    export_match = re.search(r"module\.exports\s*=\s*\{(.*?)\};", js_source, flags=re.DOTALL)
    if export_match is not None:
        exported_names = re.findall(r"\b([A-Za-z_][A-Za-z0-9_]*)\b", export_match.group(1))
        missing_exports = [
            name
            for name in exported_names
            if not re.search(rf"\bexport\s+(?:function|const|class)\s+{re.escape(name)}\b", ts_source)
        ]
        if missing_exports:
            fail(f"TypeScript index.d.ts missing exports from index.js: {', '.join(sorted(set(missing_exports)))}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--emit-manifest",
        choices=("json", "markdown"),
        help="optionally emit the generated API inventory in json or markdown",
    )
    parser.add_argument("--output", type=Path, help="write emitted manifest to a file instead of stdout")
    args = parser.parse_args()

    manifest = build_manifest()
    if args.emit_manifest:
        output = (
            json.dumps(manifest, ensure_ascii=False, indent=2) + "\n"
            if args.emit_manifest == "json"
            else render_markdown(manifest)
        )
        if args.output:
            args.output.write_text(output, encoding="utf-8")
        else:
            print(output, end="")

    reference = read(REFERENCE)
    commands = manifest["cli"]["commands"]
    flags = manifest["cli"]["flags"]
    tools = manifest["mcp"]["tools"]
    arguments = {argument for tool in tools for argument in tool["arguments"]}
    core_terms = set(manifest["core"]["types"])
    core_terms.update(manifest["core"]["constants"])
    core_terms.update(manifest["core"]["functions"])
    core_terms.update(manifest["reference_terms"])
    diagnostic_fields = list(manifest["core"]["diagnostic_fields"])

    require_tokens(reference, {f"`{item['name']}" for item in commands}, "CLI commands")
    require_tokens(reference, {f"--{item['name']}" for item in flags}, "CLI flags")
    require_tokens(reference, {f"`{tool['name']}`" for tool in tools}, "MCP tools")
    require_tokens(reference, {f"`{argument}`" for argument in arguments}, "MCP arguments")
    require_tokens(reference, {f'"{field}"' for field in diagnostic_fields}, "PortDiagnostic JSON fields")
    require_tokens(reference, core_terms, "contract terms")
    verify_sdk_schema_parity(diagnostic_fields)

    print(
        "API reference and SDK schemas match "
        f"{len(commands)} CLI commands, {len(flags)} CLI flags, "
        f"{len(tools)} MCP tools, {len(arguments)} MCP arguments, and "
        f"{len(diagnostic_fields)} PortDiagnostic JSON fields."
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
