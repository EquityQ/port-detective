#!/usr/bin/env python3
"""End-to-end MCP Stdio acceptance checks: stdout purity, handshake, and live tools."""

from __future__ import annotations

import json
import os
import queue
import socket
import subprocess
import sys
import threading
from pathlib import Path
from typing import Any


ROOT = Path(__file__).resolve().parents[1]
EXPECTED_TOOLS = {
    "inspect_port",
    "scan_dev_ports",
    "free_port",
    "clean_current_project",
    "find_free_port",
    "wait_for_port",
    "doctor",
}
FORBIDDEN_STDOUT_MARKERS = (
    "started",
    "Registered tools",
    "\x1b[",
    "waiting for a client",
    "port-detective MCP",
)


def resolve_binary() -> str:
    binary = os.environ.get("PORT_DETECTIVE_BIN") or str(
        ROOT / ("port-detective.exe" if os.name == "nt" else "port-detective")
    )
    if not Path(binary).is_file():
        sys.stderr.write(
            f"Binary not found: {binary}\n"
            "Run `go build -o port-detective .` first, or set PORT_DETECTIVE_BIN.\n"
        )
        raise SystemExit(2)
    return binary


def run_requests(binary: str, requests: list[dict[str, Any]], timeout: int = 30) -> subprocess.CompletedProcess[bytes]:
    process = subprocess.Popen(
        [binary, "mcp"],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    assert process.stdin is not None and process.stdout is not None and process.stderr is not None
    replies: queue.Queue[bytes | None] = queue.Queue()
    stdout: list[bytes] = []
    stderr: list[bytes] = []

    def read_stdout() -> None:
        assert process.stdout is not None
        for line in process.stdout:
            stdout.append(line)
            replies.put(line)
        replies.put(None)

    def read_stderr() -> None:
        assert process.stderr is not None
        stderr.append(process.stderr.read())

    readers = [
        threading.Thread(target=read_stdout, daemon=True),
        threading.Thread(target=read_stderr, daemon=True),
    ]
    for reader in readers:
        reader.start()

    try:
        for request in requests:
            process.stdin.write((json.dumps(request) + "\n").encode("utf-8"))
            process.stdin.flush()
            if "id" not in request:
                continue
            try:
                line = replies.get(timeout=timeout)
            except queue.Empty as exc:
                raise RuntimeError(f"MCP response {request['id']} timed out") from exc
            if line is None:
                raise RuntimeError(f"MCP server closed before response {request['id']}")
            response = json.loads(line)
            if response.get("jsonrpc") != "2.0" or response.get("id") != request["id"]:
                raise RuntimeError(f"Unexpected MCP response: {response!r}")
        process.stdin.close()
        process.wait(timeout=10)
    finally:
        if process.poll() is None:
            process.kill()
            process.wait(timeout=10)
        for reader in readers:
            reader.join(timeout=5)
        for stream in (process.stdin, process.stdout, process.stderr):
            stream.close()

    return subprocess.CompletedProcess(
        [binary, "mcp"],
        process.returncode,
        b"".join(stdout),
        b"".join(stderr),
    )


def init_request(client_name: str) -> dict[str, Any]:
    return {
        "jsonrpc": "2.0",
        "id": 1,
        "method": "initialize",
        "params": {
            "protocolVersion": "2024-11-05",
            "capabilities": {},
            "clientInfo": {"name": client_name, "version": "1.0"},
        },
    }


def tool_call(request_id: int, name: str, arguments: dict[str, Any]) -> dict[str, Any]:
    return {
        "jsonrpc": "2.0",
        "id": request_id,
        "method": "tools/call",
        "params": {"name": name, "arguments": arguments},
    }


def verify_stdout_purity(binary: str) -> None:
    proc = run_requests(binary, [init_request("purity-check")])
    assert proc.returncode == 0, proc.stderr.decode("utf-8", "replace")
    raw_stdout = proc.stdout.decode("utf-8", "replace")
    lines = [line for line in raw_stdout.splitlines() if line.strip()]
    assert len(lines) == 1, f"expected 1 stdout line, got {len(lines)}: {lines!r}"
    obj = json.loads(lines[0])
    assert obj.get("id") == 1 and "result" in obj, f"unexpected initialize reply: {obj!r}"
    for marker in FORBIDDEN_STDOUT_MARKERS:
        assert marker not in raw_stdout, f"stdout polluted with {marker!r}"
    print("PASS: MCP stdout purity (single JSON-RPC response, diagnostics on stderr only)")


def verify_handshake(binary: str) -> None:
    requests = [
        init_request("handshake-verifier"),
        {"jsonrpc": "2.0", "method": "notifications/initialized"},
        {"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}},
    ]
    proc = run_requests(binary, requests)
    assert proc.returncode == 0, proc.stderr.decode("utf-8", "replace")
    lines = [line for line in proc.stdout.decode("utf-8", "replace").splitlines() if line.strip()]
    responses = [json.loads(line) for line in lines]

    init = next((r for r in responses if r.get("id") == 1), None)
    assert init and "result" in init, f"initialize failed: {init!r}"

    tools_resp = next((r for r in responses if r.get("id") == 2), None)
    assert tools_resp and "result" in tools_resp, f"tools/list failed: {tools_resp!r}"
    tools = tools_resp["result"].get("tools", [])
    names = {tool["name"] for tool in tools}
    assert names == EXPECTED_TOOLS, f"tool mismatch: missing={EXPECTED_TOOLS - names}, extra={names - EXPECTED_TOOLS}"

    clean_tool = next(tool for tool in tools if tool["name"] == "clean_current_project")
    props = clean_tool["inputSchema"]["properties"]
    assert {"project_path", "ports", "dry_run"} <= props.keys(), props
    assert props["dry_run"].get("default") is True, props["dry_run"]
    print(f"PASS: MCP handshake and tools/list ({len(tools)} tools verified)")


def verify_tools(binary: str) -> None:
    os.chdir(ROOT)
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as listener:
        listener.bind(("127.0.0.1", 0))
        listener.listen(8)
        port = listener.getsockname()[1]
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as unused:
            unused.bind(("127.0.0.1", 0))
            free_port = unused.getsockname()[1]

        requests = [
            init_request("tool-verifier"),
            {"jsonrpc": "2.0", "method": "notifications/initialized"},
            tool_call(2, "inspect_port", {"port": port}),
            tool_call(3, "scan_dev_ports", {"ports": f"{port}-{port},{port}"}),
            tool_call(4, "inspect_port", {"port": 70000}),
            tool_call(5, "inspect_port", {"port": free_port}),
            tool_call(6, "clean_current_project", {"project_path": str(ROOT), "ports": str(port)}),
            tool_call(7, "inspect_port", {"port": port + 0.5}),
            tool_call(8, "free_port", {"port": port}),
            # Destructive execution must refuse to run without a preview token.
            tool_call(9, "free_port", {"port": port, "dry_run": False}),
            # An explicitly blank selection must not widen into the default scope.
            tool_call(10, "scan_dev_ports", {"ports": ""}),
            tool_call(11, "scan_dev_ports", {"preset": "web"}),
            tool_call(12, "find_free_port", {"from": 45201, "to": 45300}),
            tool_call(13, "wait_for_port", {"port": port, "state": "open", "timeout_ms": 2000, "interval_ms": 50}),
            tool_call(14, "doctor", {}),
        ]
        proc = run_requests(binary, requests)
        assert proc.returncode == 0, proc.stderr.decode("utf-8", "replace")
        lines = [line for line in proc.stdout.splitlines() if line.strip()]
        responses = {response["id"]: response for response in map(json.loads, lines)}
        assert len(lines) == 14 and set(responses) == set(range(1, 15)), responses
        assert "result" in responses[1], responses[1]

        def data(request_id: int) -> Any:
            result = responses[request_id]["result"]
            assert not result.get("isError", False), result
            return json.loads(result["content"][0]["text"])

        diagnostic = data(2)
        assert diagnostic["is_open"] and diagnostic["pid"] == os.getpid(), diagnostic
        scan = data(3)
        assert len(scan) == 1 and scan[0]["port"] == port, scan
        for invalid in (4, 7):
            assert responses[invalid]["result"].get("isError") is True, responses[invalid]
        assert data(5)["is_open"] is False, responses[5]

        clean = data(6)
        assert clean["dry_run"] is True, clean
        assert os.path.samefile(clean["cwd"], ROOT), clean
        identified_project = (diagnostic.get("project") or {}).get("path")
        if identified_project and os.path.samefile(identified_project, ROOT):
            assert clean["count"] == 1, clean
        else:
            assert clean["count"] == 0 and clean["cleaned"] == [], clean
        assert clean["count"] in (0, 1) and len(clean["cleaned"]) == clean["count"], clean
        if clean["cleaned"]:
            assert clean["cleaned"][0]["port"] == port, clean

        preview = data(8)
        assert preview["dry_run"] is True and preview["diagnostic"]["pid"] == os.getpid(), preview
        assert preview.get("preview_id"), preview
        assert preview["pre_action_diagnostic"]["pid"] == os.getpid(), preview
        assert preview["pre_action_diagnostic"]["post_action_status"] == "not_attempted", preview
        assert "preview_expires_at_unix" in preview, preview

        for refused in (9, 10):
            assert responses[refused]["result"].get("isError") is True, responses[refused]
        assert "preview_id" in responses[9]["result"]["content"][0]["text"], responses[9]

        assert isinstance(data(11), list), responses[11]
        free_suggestion = data(12)
        assert 45201 <= free_suggestion["port"] <= 45300 and free_suggestion["reserved"] is False, free_suggestion
        waited = data(13)
        assert waited["is_open"] and waited["port"] == port, waited
        doctor_report = data(14)
        assert doctor_report["status"] in {"ok", "degraded"}, doctor_report

        with socket.create_connection(("127.0.0.1", port), timeout=2):
            pass

    print("PASS: MCP live tools (inspect, scan, preview tokens, safety refusals, workflows, listener survival)")


def main() -> int:
    binary = resolve_binary()
    verify_stdout_purity(binary)
    verify_handshake(binary)
    verify_tools(binary)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
