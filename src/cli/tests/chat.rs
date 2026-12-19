//! 场景：对话命令接 provider 的 /chat*——假 provider 回固定 JSON / SSE，
//! 令牌、基地址、工作区名缺省、流式打印、错误体与 --dry-run 都在这里对账。

mod common;

use common::{Fixture, Run, bin};
use serde_json::{Value as Json, json};
use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::process::Command;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Duration;

#[derive(Clone, Debug)]
struct Recorded {
    method: String,
    target: String,
    headers: Vec<(String, String)>,
    body: String,
}

#[derive(Clone)]
struct Reply {
    status: u16,
    content_type: String,
    body: String,
}

impl Reply {
    fn json(status: u16, body: Json) -> Self {
        Reply {
            status,
            content_type: "application/json".to_string(),
            body: body.to_string(),
        }
    }
    fn sse(body: &str) -> Self {
        Reply {
            status: 200,
            content_type: "text/event-stream".to_string(),
            body: body.to_string(),
        }
    }
}

struct FakeProvider {
    base: String,
    requests: Arc<Mutex<Vec<Recorded>>>,
    stop: Arc<AtomicBool>,
    handle: Option<thread::JoinHandle<()>>,
}

impl FakeProvider {
    fn start<F>(handler: F) -> Self
    where
        F: Fn(&Recorded) -> Reply + Send + 'static,
    {
        let listener = TcpListener::bind("127.0.0.1:0").expect("绑本地端口");
        listener.set_nonblocking(true).expect("设非阻塞");
        let addr = listener.local_addr().expect("取地址");
        let requests = Arc::new(Mutex::new(Vec::new()));
        let stop = Arc::new(AtomicBool::new(false));
        let reqs = Arc::clone(&requests);
        let running = Arc::clone(&stop);
        let handle = thread::spawn(move || {
            while !running.load(Ordering::SeqCst) {
                match listener.accept() {
                    Ok((mut stream, _)) => {
                        if let Some(record) = read_request(&mut stream) {
                            let reply = handler(&record);
                            reqs.lock().expect("锁请求表").push(record);
                            write_reply(stream, &reply);
                        }
                    }
                    Err(error) if error.kind() == std::io::ErrorKind::WouldBlock => {
                        thread::sleep(Duration::from_millis(5));
                    }
                    Err(_) => break,
                }
            }
        });
        FakeProvider {
            base: format!("http://{addr}"),
            requests,
            stop,
            handle: Some(handle),
        }
    }

    fn requests(&self) -> Vec<Recorded> {
        self.requests.lock().expect("锁请求表").clone()
    }
}

impl Drop for FakeProvider {
    fn drop(&mut self) {
        self.stop.store(true, Ordering::SeqCst);
        if let Some(handle) = self.handle.take() {
            let _ = handle.join();
        }
    }
}

fn read_request(stream: &mut TcpStream) -> Option<Recorded> {
    stream
        .set_read_timeout(Some(Duration::from_secs(2)))
        .expect("设读超时");
    let mut buffer: Vec<u8> = Vec::new();
    let mut chunk = [0u8; 1024];
    loop {
        let read = stream.read(&mut chunk).ok()?;
        if read == 0 {
            return None;
        }
        buffer.extend_from_slice(&chunk[..read]);
        let Some(split) = find(&buffer, b"\r\n\r\n") else {
            continue;
        };
        let head = String::from_utf8_lossy(&buffer[..split]).to_string();
        let mut lines = head.lines();
        let mut request_line = lines.next()?.split_whitespace();
        let method = request_line.next()?.to_string();
        let target = request_line.next()?.to_string();
        let mut headers = Vec::new();
        let mut length = 0usize;
        for line in lines {
            if let Some((key, value)) = line.split_once(':') {
                let key = key.trim().to_string();
                let value = value.trim().to_string();
                if key.eq_ignore_ascii_case("content-length") {
                    length = value.parse().unwrap_or(0);
                }
                headers.push((key, value));
            }
        }
        let mut body = buffer[split + 4..].to_vec();
        while body.len() < length {
            let read = stream.read(&mut chunk).ok()?;
            if read == 0 {
                break;
            }
            body.extend_from_slice(&chunk[..read]);
        }
        body.truncate(length);
        return Some(Recorded {
            method,
            target,
            headers,
            body: String::from_utf8_lossy(&body).into_owned(),
        });
    }
}

fn find(haystack: &[u8], needle: &[u8]) -> Option<usize> {
    haystack
        .windows(needle.len())
        .position(|window| window == needle)
}

fn write_reply(mut stream: TcpStream, reply: &Reply) {
    let reason = match reply.status {
        200 => "OK",
        201 => "Created",
        204 => "No Content",
        400 => "Bad Request",
        401 => "Unauthorized",
        403 => "Forbidden",
        404 => "Not Found",
        413 => "Payload Too Large",
        500 => "Internal Server Error",
        502 => "Bad Gateway",
        _ => "OK",
    };
    let head = format!(
        "HTTP/1.1 {} {}\r\nContent-Type: {}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
        reply.status,
        reason,
        reply.content_type,
        reply.body.len()
    );
    let _ = stream.write_all(head.as_bytes());
    let _ = stream.write_all(reply.body.as_bytes());
    let _ = stream.flush();
}

fn run_chat(fix: &Fixture, server: &str, args: &[&str]) -> Run {
    let mut full: Vec<&str> = vec![
        "--server",
        server,
        "--root",
        fix.root.to_str().unwrap(),
        "--data",
        fix.data.to_str().unwrap(),
        "--artifacts",
        fix.artifacts.to_str().unwrap(),
    ];
    full.extend_from_slice(args);
    fix.run_in(
        &fix.root,
        &[("QTCLOUD_WORK_TOKEN", "test-token")],
        false,
        &full,
    )
}

fn header<'a>(request: &'a Recorded, name: &str) -> &'a str {
    request
        .headers
        .iter()
        .find(|(key, _)| key.eq_ignore_ascii_case(name))
        .map(|(_, value)| value.as_str())
        .unwrap_or_default()
}

fn write_identity(fix: &Fixture, name: &str) {
    common::write(
        &fix.data.join("workspace.yaml"),
        &format!(
            "id: 11111111-1111-4111-8111-111111111111\nname: {name}\ntitle: {name}\ndescription: \ncreated_at: 2026-12-19T00:00:00\nupdated_at: 2026-12-19T00:00:00\n"
        ),
    );
}

const SSE: &str = "event: token\ndata: {\"text\":\"你\"}\n\nevent: token\ndata: {\"text\":\"好\"}\n\nevent: thinking\ndata: {\"thinking\":\"想\"}\n\nevent: tool_start\ndata: {\"name\":\"read_file\"}\n\nevent: tool_end\ndata: {\"name\":\"read_file\"}\n\nevent: done\ndata: {}\n\n";

#[test]
fn 缺令牌时退出非零并写明环境变量() {
    let fix = Fixture::new("chat-token");
    let provider = FakeProvider::start(|_| Reply::json(200, json!({})));
    let output = Command::new(bin())
        .current_dir(&fix.root)
        .env("XDG_DATA_HOME", &fix.xdg)
        .env("XDG_CONFIG_HOME", fix.xdg.join("config"))
        .env_remove("QTCLOUD_WORK_TOKEN")
        .env_remove("QTCLOUD_WORK_API_BASE_URL")
        .args(["--server", &provider.base, "chat", "你好"])
        .output()
        .expect("跑 qtcloud-work");
    assert_ne!(output.status.code(), Some(0), "缺令牌该退出非 0");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(
        stderr.contains("QTCLOUD_WORK_TOKEN"),
        "标准错误要写清环境变量：{stderr}"
    );
    assert!(
        stderr.contains("auth login"),
        "标准错误要给出保存令牌的修法：{stderr}"
    );
    assert!(provider.requests().is_empty(), "缺令牌不该发请求");
}

#[test]
fn chat是单一动作新建对话并流式发言() {
    let fix = Fixture::new("chat-single");
    let provider = FakeProvider::start(|request| {
        match (request.method.as_str(), request.target.as_str()) {
            ("POST", "/chat") => Reply::json(
                201,
                json!({"id":"c1","title":"整理资料","createdAt":"2026-12-19T10:00:00+08:00","updatedAt":"2026-12-19T10:00:00+08:00"}),
            ),
            ("POST", "/chat/c1/messages") => Reply::sse(SSE),
            _ => Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}})),
        }
    });

    let out = run_chat(&fix, &provider.base, &["chat", "整理资料"]);
    assert!(out.ok(), "{}", out.crop());
    assert_eq!(out.stdout(), "你好", "{}", out.crop());
    let shown = out.crop();
    assert!(shown.contains("对话：c1"), "{}", out.crop());
    assert!(shown.contains("工具开始：read_file"), "{}", out.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 2, "新建对话后发消息");
    assert_eq!(requests[0].method, "POST");
    assert_eq!(requests[0].target, "/chat");
    assert_eq!(header(&requests[0], "X-Qtcloud-Work-Token"), "test-token");
    assert_eq!(requests[1].method, "POST");
    assert_eq!(requests[1].target, "/chat/c1/messages");
    let body: Json = serde_json::from_str(&requests[1].body).expect("chat 请求体");
    assert_eq!(body["message"], "整理资料");
    assert_eq!(body["workspace"], "", "没有本地身份时不带工作区");

    write_identity(&fix, "daily");
    let json_chat = run_chat(&fix, &provider.base, &["chat", "总结一下", "--json"]);
    assert!(json_chat.ok(), "{}", json_chat.crop());
    let payload: Json = serde_json::from_str(json_chat.stdout().trim()).expect("chat JSON");
    assert_eq!(payload["data"]["conversation"], "c1");
    assert_eq!(payload["data"]["reply"], "你好");
    let requests = provider.requests();
    let body: Json = serde_json::from_str(&requests.last().unwrap().body).expect("chat 请求体");
    assert_eq!(body["workspace"], "daily", "缺省取 workspace.yaml 的 name");

    let before = provider.requests().len();
    let dry = run_chat(&fix, &provider.base, &["chat", "预演一下", "--dry-run"]);
    assert!(dry.ok(), "{}", dry.crop());
    assert!(dry.crop().contains("预演"), "{}", dry.crop());
    assert_eq!(provider.requests().len(), before, "预演不发请求");
}

#[test]
fn 消息历史与流式发言() {
    let fix = Fixture::new("chat-send");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        match (request.method.as_str(), request.target.as_str()) {
            ("GET", "/chat/c1/messages") => Reply::json(
                200,
                json!({"messages":[{"id":"m1","role":"user","content":"总结一下","workspace":"daily","createdAt":"2026-12-19T10:00:10+08:00"},{"id":"m2","role":"assistant","content":"好的","createdAt":"2026-12-19T10:00:12+08:00"}]}),
            ),
            ("POST", "/chat/c1/messages") => Reply::sse(SSE),
            _ => Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}})),
        }
    });

    let history = run_chat(&fix, &provider.base, &["message", "list", "c1", "--json"]);
    assert!(history.ok(), "{}", history.crop());
    let payload: Json = serde_json::from_str(history.stdout().trim()).expect("messages JSON");
    assert_eq!(payload["data"]["messages"].as_array().unwrap().len(), 2);

    let sent = run_chat(
        &fix,
        &provider.base,
        &["message", "create", "c1", "总结一下"],
    );
    assert!(sent.ok(), "{}", sent.crop());
    assert_eq!(
        sent.stdout(),
        "你好",
        "token 逐块印、不换行：{}",
        sent.crop()
    );
    let stderr = sent.crop();
    assert!(stderr.contains("工具开始：read_file"), "{}", sent.crop());
    assert!(stderr.contains("工具结束：read_file"), "{}", sent.crop());
    let requests = provider.requests();
    let send_request = requests.last().expect("发消息请求");
    let body: Json = serde_json::from_str(&send_request.body).expect("send 请求体");
    assert_eq!(body["message"], "总结一下");
    assert_eq!(body["workspace"], "daily", "缺省取 workspace.yaml 的 name");

    let json_send = run_chat(
        &fix,
        &provider.base,
        &[
            "message",
            "create",
            "c1",
            "再来",
            "--workspace",
            "other",
            "--json",
        ],
    );
    assert!(json_send.ok(), "{}", json_send.crop());
    let payload: Json = serde_json::from_str(json_send.stdout().trim()).expect("send JSON");
    assert_eq!(payload["data"]["conversation"], "c1");
    assert_eq!(payload["data"]["reply"], "你好");
    let requests = provider.requests();
    let body: Json = serde_json::from_str(&requests.last().unwrap().body).expect("send 请求体");
    assert_eq!(body["workspace"], "other", "--workspace 另指");
}

#[test]
fn 工作区变更与写回及预演() {
    let fix = Fixture::new("chat-workspace");
    let change = json!({"action":"update","category":"journal","resource":"report.md","path":"workspaces/daily/categories/journal/artifacts/report.md","size":120});
    let provider = FakeProvider::start(move |request| {
        match (request.method.as_str(), request.target.as_str()) {
            ("GET", "/chat/c1/workspace/changes?workspace=daily") => {
                Reply::json(200, json!({"workspace":"daily","changes":[change]}))
            }
            ("GET", "/chat/c1/workspace/changes?workspace=other") => {
                Reply::json(200, json!({"workspace":"other","changes":[]}))
            }
            ("POST", "/chat/c1/workspace/apply") => Reply::json(
                200,
                json!({"workspace":"daily","applied":1,"changes":[change]}),
            ),
            _ => Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}})),
        }
    });

    let missing = run_chat(&fix, &provider.base, &["change", "list", "c1"]);
    assert!(!missing.ok(), "两者都没有该报错：{}", missing.crop());
    assert!(missing.crop().contains("缺工作区名"), "{}", missing.crop());
    assert!(missing.crop().contains("--workspace"), "{}", missing.crop());
    assert!(provider.requests().is_empty(), "缺工作区名不该发请求");

    write_identity(&fix, "daily");
    let listed = run_chat(&fix, &provider.base, &["change", "list", "c1"]);
    assert!(listed.ok(), "{}", listed.crop());
    assert!(listed.crop().contains("report.md"), "{}", listed.crop());

    let other = run_chat(
        &fix,
        &provider.base,
        &["change", "list", "c1", "--workspace", "other"],
    );
    assert!(other.ok(), "{}", other.crop());

    let before = provider.requests().len();
    let dry = run_chat(
        &fix,
        &provider.base,
        &["change", "apply", "c1", "--dry-run"],
    );
    assert!(dry.ok(), "{}", dry.crop());
    assert!(dry.crop().contains("预演"), "{}", dry.crop());
    assert!(dry.crop().contains("report.md"), "{}", dry.crop());
    let after_dry = provider.requests();
    assert_eq!(after_dry.len(), before + 1, "预演只调 changes");
    assert_eq!(after_dry.last().unwrap().method, "GET");
    assert_eq!(
        after_dry.last().unwrap().target,
        "/chat/c1/workspace/changes?workspace=daily"
    );

    let applied = run_chat(&fix, &provider.base, &["change", "apply", "c1"]);
    assert!(applied.ok(), "{}", applied.crop());
    assert!(applied.crop().contains("已写回 1 项"), "{}", applied.crop());
    let requests = provider.requests();
    let last = requests.last().unwrap();
    assert_eq!(last.method, "POST");
    assert_eq!(last.target, "/chat/c1/workspace/apply");
    let body: Json = serde_json::from_str(&last.body).expect("apply 请求体");
    assert_eq!(body["workspace"], "daily");
}

#[test]
fn provider错误体与流内错误都退出非零() {
    let fix = Fixture::new("chat-error");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| match request.target.as_str() {
        "/chat" => Reply::json(
            404,
            json!({"error":{"code":"not_found","message":"对话接口不可用"}}),
        ),
        "/chat/c1/messages" => Reply::sse("event: error\ndata: {\"message\":\"上游挂了\"}\n\n"),
        _ => Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}})),
    });

    let missing = run_chat(&fix, &provider.base, &["chat", "你好"]);
    assert!(!missing.ok(), "404 该退出非零：{}", missing.crop());
    assert!(missing.crop().contains("HTTP 404"), "{}", missing.crop());
    assert!(missing.crop().contains("not_found"), "{}", missing.crop());
    assert!(
        missing.crop().contains("对话接口不可用"),
        "{}",
        missing.crop()
    );

    let failed = run_chat(&fix, &provider.base, &["message", "create", "c1", "试"]);
    assert!(!failed.ok(), "流内 error 该退出非零：{}", failed.crop());
    assert!(failed.crop().contains("上游挂了"), "{}", failed.crop());
}

#[test]
fn 配置里的令牌也能用于远端请求() {
    let fix = Fixture::new("chat-config-token");
    let provider =
        FakeProvider::start(
            |request| match (request.method.as_str(), request.target.as_str()) {
                ("POST", "/chat") => Reply::json(201, json!({"id":"c9","title":"你好"})),
                ("POST", "/chat/c9/messages") => Reply::sse(SSE),
                _ => Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}})),
            },
        );
    let login = fix.run_in(&fix.root, &[], false, &["auth", "login", "cfg-token"]);
    assert!(login.ok(), "{}", login.crop());

    let output = Command::new(bin())
        .current_dir(&fix.root)
        .env("XDG_DATA_HOME", &fix.xdg)
        .env("XDG_CONFIG_HOME", fix.xdg.join("config"))
        .env_remove("QTCLOUD_WORK_TOKEN")
        .env_remove("QTCLOUD_WORK_API_BASE_URL")
        .args([
            "--server",
            &provider.base,
            "--data",
            fix.data.to_str().unwrap(),
            "chat",
            "你好",
        ])
        .output()
        .expect("跑 qtcloud-work");
    assert_eq!(
        output.status.code(),
        Some(0),
        "{}",
        String::from_utf8_lossy(&output.stderr)
    );
    let requests = provider.requests();
    assert_eq!(requests.len(), 2);
    assert_eq!(header(&requests[0], "X-Qtcloud-Work-Token"), "cfg-token");
}
