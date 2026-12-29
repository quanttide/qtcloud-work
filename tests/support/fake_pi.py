"""qtcloud-pi 的确定性替身：只实现 provider 用到的接口。

计数必须来自 provider 注入的 `[工作区资料]` 清单，不硬编码；没有清单时
明确说无法确定，供阴性对照使用。
"""

from __future__ import annotations

import json
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

LISTING_PREFIX = "- workspaces/"
WORKSPACE_CONTEXT = "[工作区资料]"


def reply_text(message: str) -> str:
    """按收到的资料清单计数，生成替身的回答。"""
    if WORKSPACE_CONTEXT not in message:
        return "没有提供工作区上下文，无法确定文档数。"

    context, _separator, _user = message.partition("[用户消息]")
    lines = context.splitlines()
    count = sum(1 for line in lines if line.startswith(LISTING_PREFIX))
    title = ""
    for line in lines:
        if line.startswith("工作区："):
            title = line.split("：", 1)[1].split("（", 1)[0]
            break
    label = title or "这个工作区"
    return f"{label}共有 {count} 个文档。"


def _agent_id(path: str, suffix: str) -> str:
    prefix = "/agents/"
    if not path.startswith(prefix) or not path.endswith(suffix):
        return ""
    return path[len(prefix) : len(path) - len(suffix)]


class _State:
    def __init__(self) -> None:
        self.lock = threading.Lock()
        self.agents: dict[str, dict[str, str]] = {}
        self.messages: list[str] = []
        self.next_id = 1

    def new_agent(self) -> str:
        agent_id = f"sbx-{self.next_id}"
        self.next_id += 1
        self.agents[agent_id] = {}
        return agent_id


class FakePi:
    """跑在本进程线程里的 qtcloud-pi 替身。"""

    def __init__(self) -> None:
        self.state = _State()
        self._server = ThreadingHTTPServer(("127.0.0.1", 0), self._handler())
        self._thread = threading.Thread(target=self._server.serve_forever, daemon=True)

    @property
    def base_url(self) -> str:
        host, port = self._server.server_address
        return f"http://{host}:{port}"

    @property
    def messages(self) -> list[str]:
        with self.state.lock:
            return list(self.state.messages)

    def agent_ids(self) -> list[str]:
        with self.state.lock:
            return list(self.state.agents)

    def files(self, agent_id: str) -> dict[str, str]:
        with self.state.lock:
            return dict(self.state.agents.get(agent_id, {}))

    def start(self) -> "FakePi":
        self._thread.start()
        return self

    def stop(self) -> None:
        self._server.shutdown()
        self._server.server_close()

    def _handler(self):
        fake = self

        class Handler(BaseHTTPRequestHandler):
            protocol_version = "HTTP/1.1"

            def log_message(self, *_args) -> None:  # noqa: D401
                return

            def _read_json(self) -> dict:
                length = int(self.headers.get("Content-Length") or 0)
                raw = self.rfile.read(length) if length else b""
                return json.loads(raw.decode("utf-8")) if raw else {}

            def _send(self, status: int, body: bytes = b"", content_type: str = "application/json; charset=utf-8") -> None:
                self.send_response(status)
                if body:
                    self.send_header("Content-Type", content_type)
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                if body:
                    self.wfile.write(body)

            def _json(self, status: int, payload: dict) -> None:
                self._send(status, json.dumps(payload, ensure_ascii=False).encode("utf-8"))

            def do_POST(self) -> None:
                path = urlparse(self.path).path
                if path == "/agents":
                    with fake.state.lock:
                        agent_id = fake.state.new_agent()
                    self._json(201, {"id": agent_id})
                    return

                agent_id = _agent_id(path, "/messages")
                if agent_id:
                    body = self._read_json()
                    message = body.get("message", "")
                    with fake.state.lock:
                        if agent_id not in fake.state.agents:
                            self._json(404, {"error": "not found"})
                            return
                        fake.state.messages.append(message)
                    text = reply_text(message)
                    data = json.dumps({"text": text}, ensure_ascii=False)
                    sse = f"event: token\ndata: {data}\n\nevent: done\ndata: {{}}\n\n"
                    self._send(200, sse.encode("utf-8"), "text/event-stream")
                    return

                self._json(404, {"error": "not found"})

            def do_PUT(self) -> None:
                path = urlparse(self.path).path
                agent_id = _agent_id(path, "/files")
                if agent_id:
                    body = self._read_json()
                    with fake.state.lock:
                        files = fake.state.agents.get(agent_id)
                        if files is None:
                            self._json(404, {"error": "not found"})
                            return
                        files[body["path"]] = body.get("content", "")
                    self._send(204)
                    return
                self._json(404, {"error": "not found"})

            def do_GET(self) -> None:
                parsed = urlparse(self.path)
                path = parsed.path
                query = parse_qs(parsed.query)
                if path == "/health":
                    self._json(200, {"status": "ok"})
                    return

                agent_id = _agent_id(path, "/files/list")
                if agent_id:
                    with fake.state.lock:
                        files = fake.state.agents.get(agent_id)
                    if files is None:
                        self._json(404, {"error": "not found"})
                        return
                    prefix = query.get("prefix", [""])[0]
                    names = sorted(name for name in files if name.startswith(prefix))
                    self._json(200, {"files": names})
                    return

                agent_id = _agent_id(path, "/files")
                if agent_id:
                    file_path = query.get("path", [""])[0]
                    with fake.state.lock:
                        files = fake.state.agents.get(agent_id)
                        content = files.get(file_path) if files is not None else None
                    if content is None:
                        self._json(404, {"error": "not found"})
                        return
                    self._json(200, {"path": file_path, "content": content})
                    return

                self._json(404, {"error": "not found"})

            def do_DELETE(self) -> None:
                parsed = urlparse(self.path)
                path = parsed.path
                query = parse_qs(parsed.query)

                agent_id = _agent_id(path, "/files")
                if agent_id:
                    file_path = query.get("path", [""])[0]
                    with fake.state.lock:
                        files = fake.state.agents.get(agent_id)
                        if files is not None:
                            files.pop(file_path, None)
                    self._send(204)
                    return

                if path.startswith("/agents/"):
                    agent_id = path[len("/agents/") :]
                    with fake.state.lock:
                        if agent_id not in fake.state.agents:
                            self._json(404, {"error": "not found"})
                            return
                        del fake.state.agents[agent_id]
                    self._send(204)
                    return

                self._json(404, {"error": "not found"})

        return Handler
