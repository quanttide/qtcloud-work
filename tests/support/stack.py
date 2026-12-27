"""端到端测试栈：起 provider、装夹具、代跑 CLI、读消息历史。"""

from __future__ import annotations

import json
import os
import socket
import subprocess
import time
from dataclasses import dataclass
from pathlib import Path
from typing import IO
from urllib.error import HTTPError
from urllib.parse import quote
from urllib.request import Request, urlopen

from support.fake_pi import FakePi

TEST_TOKEN = "e2e-test-token"


def quote_segment(value: str) -> str:
    return quote(value, safe="")


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


@dataclass
class ProviderHandle:
    process: subprocess.Popen
    base_url: str
    log_path: Path
    log_file: IO[str]


@dataclass
class Stack:
    base_url: str
    token: str
    store: Path
    xdg: Path
    cli_bin: Path
    fake_pi: FakePi
    log_path: Path

    def headers(self, json_body: bool = False) -> dict[str, str]:
        headers = {"X-Qtcloud-Work-Token": self.token}
        if json_body:
            headers["Content-Type"] = "application/json; charset=utf-8"
        return headers

    def request(
        self,
        method: str,
        path: str,
        data: bytes | None = None,
        headers: dict[str, str] | None = None,
        timeout: float = 30,
    ) -> tuple[int, bytes, object]:
        request = Request(
            self.base_url + path,
            data=data,
            method=method,
            headers=headers or self.headers(),
        )
        try:
            with urlopen(request, timeout=timeout) as response:
                return response.status, response.read(), response.headers
        except HTTPError as error:
            body = error.read().decode("utf-8", "replace")
            raise AssertionError(f"{method} {path} -> HTTP {error.code}: {body}") from error

    def json_request(self, method: str, path: str, payload=None):
        data = None
        headers = self.headers()
        if payload is not None:
            data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            headers = self.headers(json_body=True)
        status, body, _ = self.request(method, path, data=data, headers=headers)
        return status, json.loads(body) if body else None


def wait_health(base_url: str, timeout: float = 30) -> None:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        try:
            with urlopen(base_url + "/healthz", timeout=1) as response:
                if response.status == 200:
                    return
        except Exception:
            pass
        time.sleep(0.05)
    raise TimeoutError(f"{base_url}/healthz 在 {timeout} 秒内没通")


def start_provider(
    provider_bin: Path,
    fake_pi: FakePi,
    store: Path,
    log_path: Path,
) -> ProviderHandle:
    port = free_port()
    base_url = f"http://127.0.0.1:{port}"
    env = os.environ.copy()
    for key in (
        "QTCLOUD_WORK_AUTH_JWKS_URL",
        "QTCLOUD_WORK_AUTH_PUBLIC_KEY",
        "QTCLOUD_WORK_AUTH_PUBLIC_KEY_FILE",
    ):
        env.pop(key, None)
    env.update(
        {
            "LISTEN_ADDR": f"127.0.0.1:{port}",
            "QTCLOUD_WORK_STORE_DRIVER": "file",
            "QTCLOUD_WORK_STORE_PATH": str(store),
            "QTCLOUD_WORK_TOKEN": TEST_TOKEN,
            "QTCLOUD_PI_BASE_URL": fake_pi.base_url,
        }
    )

    log_file = log_path.open("w", encoding="utf-8")
    process = subprocess.Popen([str(provider_bin)], env=env, stdout=log_file, stderr=log_file)
    handle = ProviderHandle(process=process, base_url=base_url, log_path=log_path, log_file=log_file)
    try:
        wait_health(base_url)
    except Exception:
        stop_provider(handle)
        raise RuntimeError(f"provider 没起来，日志：\n{log_path.read_text(encoding='utf-8')}")
    return handle


def stop_provider(handle: ProviderHandle) -> None:
    process = handle.process
    if process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=10)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=5)
    handle.log_file.close()


def create_workspace(stack: Stack, name: str, title: str) -> dict:
    status, payload = stack.json_request("POST", "/workspaces", {"name": name, "title": title})
    assert status == 201, payload
    return payload


def put_artifact(stack: Stack, workspace: str, category: str, name: str, content: str) -> None:
    path = (
        f"/workspaces/{quote_segment(workspace)}"
        f"/categories/{quote_segment(category)}"
        f"/artifacts/{quote_segment(name)}"
    )
    headers = stack.headers()
    headers["Content-Type"] = "text/plain; charset=utf-8"
    status, _, _ = stack.request("PUT", path, data=content.encode("utf-8"), headers=headers)
    assert status == 200, status


def seed_documents(
    stack: Stack,
    workspace: str,
    documents: dict[str, list[str]],
    limit: int | None = None,
) -> list[tuple[str, str]]:
    created: list[tuple[str, str]] = []
    for category, names in documents.items():
        for name in names:
            if limit is not None and len(created) >= limit:
                return created
            content = f"# {name}\n\n{category} 下的 {name}。\n"
            put_artifact(stack, workspace, category, name, content)
            created.append((category, name))
    return created


def count_documents(stack: Stack, workspace: str) -> tuple[dict[str, list[str]], int]:
    status, payload = stack.json_request(
        "GET", f"/workspaces/{quote_segment(workspace)}/categories"
    )
    assert status == 200, payload
    per_category: dict[str, list[str]] = {}
    for category in payload["categories"]:
        name = category["name"]
        status, payload = stack.json_request(
            "GET",
            f"/workspaces/{quote_segment(workspace)}/categories/{quote_segment(name)}/artifacts",
        )
        assert status == 200, payload
        per_category[name] = [artifact["name"] for artifact in payload["artifacts"]]
    return per_category, sum(len(names) for names in per_category.values())


def run_chat(stack: Stack, message: str, workspace: str | None = None):
    arguments = [str(stack.cli_bin), "chat", message]
    if workspace is not None:
        arguments.extend(["--workspace", workspace])
    arguments.append("--json")

    env = os.environ.copy()
    env.pop("QTCLOUD_WORK_ROOT", None)
    env.update(
        {
            "QTCLOUD_WORK_API_BASE_URL": stack.base_url,
            "QTCLOUD_WORK_TOKEN": stack.token,
            "XDG_DATA_HOME": str(stack.xdg / "data"),
            "XDG_CONFIG_HOME": str(stack.xdg / "config"),
        }
    )
    process = subprocess.run(arguments, capture_output=True, text=True, timeout=180, env=env)
    try:
        payload = json.loads(process.stdout) if process.stdout.strip() else None
    except json.JSONDecodeError:
        payload = None
    return process, payload


def get_messages(stack: Stack, conversation: str) -> list[dict]:
    status, payload = stack.json_request(
        "GET", f"/chat/{quote_segment(conversation)}/messages"
    )
    assert status == 200, payload
    return payload["messages"]
