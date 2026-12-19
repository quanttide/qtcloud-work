//! 场景：产物命令接 provider 的产物接口——假 provider 回正文与非 JSON 响应头，
//! 读正文原样到 stdout、--json 的 etag 与 content、404、上传、If-Match、409 与
//! --dry-run 都在这里对账。

mod common;

use common::{Fixture, Run};
use serde_json::{Value as Json, json};
use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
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
    headers: Vec<(String, String)>,
    body: String,
}

impl Reply {
    fn json(status: u16, body: Json) -> Self {
        Reply {
            status,
            content_type: "application/json".to_string(),
            headers: Vec::new(),
            body: body.to_string(),
        }
    }

    fn body(status: u16, body: &str, etag: &str) -> Self {
        Reply {
            status,
            content_type: "text/markdown; charset=utf-8".to_string(),
            headers: vec![
                ("ETag".to_string(), etag.to_string()),
                (
                    "Last-Modified".to_string(),
                    "Sat, 19 Dec 2026 04:00:00 GMT".to_string(),
                ),
            ],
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
        409 => "Conflict",
        413 => "Payload Too Large",
        500 => "Internal Server Error",
        502 => "Bad Gateway",
        _ => "OK",
    };
    let mut head = format!(
        "HTTP/1.1 {} {}\r\nContent-Type: {}\r\nContent-Length: {}\r\nConnection: close\r\n",
        reply.status,
        reason,
        reply.content_type,
        reply.body.len()
    );
    for (key, value) in &reply.headers {
        head.push_str(&format!("{key}: {value}\r\n"));
    }
    head.push_str("\r\n");
    let _ = stream.write_all(head.as_bytes());
    let _ = stream.write_all(reply.body.as_bytes());
    let _ = stream.flush();
}

fn run_artifact(fix: &Fixture, server: &str, args: &[&str]) -> Run {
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

const CONTENT: &str = "# 报告\n正文没有结尾换行";
const PATH: &str = "/workspaces/daily/categories/report/artifacts/review-ui-shot-v2.md";

#[test]
fn get正文原样到标准输出() {
    let fix = Fixture::new("artifact-get");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        if request.method == "GET" && request.target == PATH {
            Reply::body(200, CONTENT, "\"ABC123\"")
        } else {
            Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            )
        }
    });

    let got = run_artifact(
        &fix,
        &provider.base,
        &["artifact", "get", "report/review-ui-shot-v2.md"],
    );
    assert!(got.ok(), "{}", got.crop());
    assert_eq!(
        got.stdout(),
        CONTENT,
        "正文原样、不加话与换行：{}",
        got.crop()
    );
    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(requests[0].method, "GET");
    assert_eq!(requests[0].target, PATH);
    assert_eq!(header(&requests[0], "X-Qtcloud-Work-Token"), "test-token");
}

#[test]
fn get_json带etag与content() {
    let fix = Fixture::new("artifact-get-json");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        if request.method == "GET" && request.target == PATH {
            Reply::body(200, CONTENT, "\"ABC123\"")
        } else {
            Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            )
        }
    });

    let got = run_artifact(
        &fix,
        &provider.base,
        &["artifact", "get", "report/review-ui-shot-v2.md", "--json"],
    );
    assert!(got.ok(), "{}", got.crop());
    let payload: Json = serde_json::from_str(got.stdout().trim()).expect("get JSON");
    assert_eq!(payload["data"]["workspace"], "daily");
    assert_eq!(payload["data"]["category"], "report");
    assert_eq!(payload["data"]["artifact"], "review-ui-shot-v2.md");
    assert_eq!(payload["data"]["etag"], "\"ABC123\"", "etag 取响应头原值");
    assert_eq!(payload["data"]["content"], CONTENT);
    assert!(
        got.stdout().trim_start().starts_with('{'),
        "JSON 模式只印信封"
    );
}

#[test]
fn get_404说清产物不存在并退出非零() {
    let fix = Fixture::new("artifact-get-404");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|_| {
        Reply::json(
            404,
            json!({"error":{"code":"not_found","message":"产物不存在"}}),
        )
    });

    let missing = run_artifact(
        &fix,
        &provider.base,
        &["artifact", "get", "report/absent.md"],
    );
    assert!(!missing.ok(), "404 该退出非零：{}", missing.crop());
    assert!(missing.crop().contains("产物不存在"), "{}", missing.crop());
    assert!(missing.crop().contains("HTTP 404"), "{}", missing.crop());
    assert!(missing.crop().contains("not_found"), "{}", missing.crop());
}

#[test]
fn put成功上传整份正文() {
    let fix = Fixture::new("artifact-put");
    write_identity(&fix, "daily");
    let file = fix.root.join("upload.md");
    common::write(&file, CONTENT);
    let provider = FakeProvider::start(|request| {
        if request.method == "PUT" && request.target == PATH {
            Reply::json(
                200,
                json!({
                    "name": "review-ui-shot-v2.md",
                    "size": CONTENT.len(),
                    "etag": "\"NEW123\"",
                    "updatedAt": "2026-12-19T12:00:00+08:00"
                }),
            )
        } else {
            Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            )
        }
    });

    let put = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "update",
            "report/review-ui-shot-v2.md",
            file.to_str().unwrap(),
            "--json",
        ],
    );
    assert!(put.ok(), "{}", put.crop());
    let payload: Json = serde_json::from_str(put.stdout().trim()).expect("put JSON");
    assert_eq!(payload["data"]["workspace"], "daily");
    assert_eq!(payload["data"]["category"], "report");
    assert_eq!(payload["data"]["artifact"], "review-ui-shot-v2.md");
    assert_eq!(payload["data"]["etag"], "\"NEW123\"");
    assert_eq!(payload["data"]["size"], CONTENT.len());
    assert_eq!(payload["data"]["updatedAt"], "2026-12-19T12:00:00+08:00");

    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(requests[0].method, "PUT");
    assert_eq!(requests[0].target, PATH);
    assert_eq!(requests[0].body, CONTENT, "请求体是文件整份正文");
    assert_eq!(header(&requests[0], "X-Qtcloud-Work-Token"), "test-token");
    assert_eq!(
        header(&requests[0], "If-Match"),
        "",
        "没给 --if-match 不带该头"
    );
}

#[test]
fn put带if_match发出头部() {
    let fix = Fixture::new("artifact-put-if-match");
    write_identity(&fix, "daily");
    let file = fix.root.join("upload.md");
    common::write(&file, CONTENT);
    let provider = FakeProvider::start(|_| {
        Reply::json(
            200,
            json!({
                "name": "review-ui-shot-v2.md",
                "size": CONTENT.len(),
                "etag": "\"NEXT\"",
                "updatedAt": "2026-12-19T12:00:00+08:00"
            }),
        )
    });

    let put = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "update",
            "report/review-ui-shot-v2.md",
            file.to_str().unwrap(),
            "--if-match",
            "\"ABC123\"",
        ],
    );
    assert!(put.ok(), "{}", put.crop());
    assert!(put.crop().contains("已上传产物"), "{}", put.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(
        header(&requests[0], "If-Match"),
        "\"ABC123\"",
        "If-Match 头原样带出"
    );
}

#[test]
fn put_409冲突报重读再写() {
    let fix = Fixture::new("artifact-put-409");
    write_identity(&fix, "daily");
    let file = fix.root.join("upload.md");
    common::write(&file, CONTENT);
    let provider = FakeProvider::start(|_| {
        Reply::json(
            409,
            json!({"error":{"code":"etag_mismatch","message":"ETag 不匹配"}}),
        )
    });

    let put = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "update",
            "report/review-ui-shot-v2.md",
            file.to_str().unwrap(),
            "--if-match",
            "\"OLD\"",
        ],
    );
    assert!(!put.ok(), "409 该退出非零：{}", put.crop());
    assert!(put.crop().contains("HTTP 409"), "{}", put.crop());
    assert!(put.crop().contains("etag_mismatch"), "{}", put.crop());
    assert!(put.crop().contains("重读再写"), "{}", put.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(header(&requests[0], "If-Match"), "\"OLD\"");
}

#[test]
fn dry_run只说不传() {
    let fix = Fixture::new("artifact-dry-run");
    write_identity(&fix, "daily");
    let file = fix.root.join("upload.md");
    common::write(&file, CONTENT);
    let provider = FakeProvider::start(|_| Reply::json(200, json!({})));

    let dry = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "update",
            "report/review-ui-shot-v2.md",
            file.to_str().unwrap(),
            "--dry-run",
        ],
    );
    assert!(dry.ok(), "{}", dry.crop());
    assert!(dry.crop().contains("预演"), "{}", dry.crop());
    assert!(dry.crop().contains("将上传产物"), "{}", dry.crop());
    assert!(provider.requests().is_empty(), "--dry-run 不该发请求");
}

const LIST_PATH: &str = "/workspaces/daily/categories/report/artifacts";

#[test]
fn list列出类别下的产物元信息() {
    let fix = Fixture::new("artifact-list");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        if request.method == "GET" && request.target == LIST_PATH {
            Reply::json(
                200,
                json!({"artifacts":[
                    {"name":"review.md","size":12,"etag":"\"E1\"","updated_at":"2026-12-19T12:00:00+08:00"},
                    {"name":"draft.md","size":3,"etag":"\"E2\"","updated_at":"2026-12-19T11:00:00+08:00"}
                ]}),
            )
        } else {
            Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            )
        }
    });

    let listed = run_artifact(
        &fix,
        &provider.base,
        &["artifact", "list", "report", "--json"],
    );
    assert!(listed.ok(), "{}", listed.crop());
    let payload: Json = serde_json::from_str(listed.stdout().trim()).expect("list JSON");
    assert_eq!(payload["data"]["artifacts"][0]["name"], "review.md");
    assert_eq!(payload["data"]["artifacts"][1]["size"], 3);

    let text = run_artifact(&fix, &provider.base, &["artifact", "list", "report"]);
    assert!(text.ok(), "{}", text.crop());
    assert!(text.crop().contains("review.md"), "{}", text.crop());
    assert!(text.crop().contains("draft.md"), "{}", text.crop());
    let requests = provider.requests();
    assert_eq!(requests[0].method, "GET");
    assert_eq!(requests[0].target, LIST_PATH);
}

#[test]
fn create先读一次确认不存在() {
    let fix = Fixture::new("artifact-create");
    write_identity(&fix, "daily");
    let file = fix.root.join("upload.md");
    common::write(&file, CONTENT);
    let provider = FakeProvider::start(|request| {
        match (request.method.as_str(), request.target.as_str()) {
            ("GET", PATH) => Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            ),
            ("PUT", PATH) => Reply::json(
                200,
                json!({"name":"review-ui-shot-v2.md","size":CONTENT.len(),"etag":"\"NEW\"","updatedAt":"2026-12-19T12:00:00+08:00"}),
            ),
            _ => Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            ),
        }
    });

    let made = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "create",
            "report/review-ui-shot-v2.md",
            file.to_str().unwrap(),
        ],
    );
    assert!(made.ok(), "{}", made.crop());
    assert!(made.crop().contains("已上传产物"), "{}", made.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 2, "先 GET 一次再 PUT");
    assert_eq!(requests[0].method, "GET");
    assert_eq!(requests[1].method, "PUT");
    assert_eq!(requests[1].body, CONTENT);
}

#[test]
fn create已存在时报冲突并提示改用update() {
    let fix = Fixture::new("artifact-create-conflict");
    write_identity(&fix, "daily");
    let file = fix.root.join("upload.md");
    common::write(&file, CONTENT);
    let provider = FakeProvider::start(|request| {
        if request.method == "GET" && request.target == PATH {
            Reply::body(200, CONTENT, "\"OLD\"")
        } else {
            Reply::json(200, json!({}))
        }
    });

    let made = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "create",
            "report/review-ui-shot-v2.md",
            file.to_str().unwrap(),
        ],
    );
    assert!(!made.ok(), "已存在该报冲突退出非零：{}", made.crop());
    assert!(made.crop().contains("产物已存在"), "{}", made.crop());
    assert!(made.crop().contains("artifact update"), "{}", made.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 1, "存在就挡，不再 PUT");
    assert_eq!(requests[0].method, "GET");
}

#[test]
fn delete动作与预演() {
    let fix = Fixture::new("artifact-delete");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        if request.method == "DELETE" && request.target == PATH {
            Reply::json(204, json!({}))
        } else {
            Reply::json(
                404,
                json!({"error":{"code":"not_found","message":"产物不存在"}}),
            )
        }
    });

    let dry = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "delete",
            "report/review-ui-shot-v2.md",
            "--dry-run",
        ],
    );
    assert!(dry.ok(), "{}", dry.crop());
    assert!(dry.crop().contains("预演"), "{}", dry.crop());
    assert!(provider.requests().is_empty(), "--dry-run 不该发请求");

    let removed = run_artifact(
        &fix,
        &provider.base,
        &["artifact", "delete", "report/review-ui-shot-v2.md"],
    );
    assert!(removed.ok(), "{}", removed.crop());
    assert!(removed.crop().contains("已删产物"), "{}", removed.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(requests[0].method, "DELETE");
    assert_eq!(requests[0].target, PATH);
}

#[test]
fn workspace_list列出provider工作区() {
    let fix = Fixture::new("workspace-list");
    let provider = FakeProvider::start(|request| {
        if request.method == "GET" && request.target == "/workspaces" {
            Reply::json(
                200,
                json!({"workspaces":[{"id":"w1","name":"daily","title":"日报","description":"每天整理","created_at":"2026-12-19T00:00:00Z","updated_at":"2026-12-19T10:00:00Z"}]}),
            )
        } else {
            Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}}))
        }
    });

    let out = run_artifact(&fix, &provider.base, &["workspace", "list", "--json"]);
    assert!(out.ok(), "{}", out.crop());
    let payload: Json = serde_json::from_str(out.stdout().trim()).expect("workspace list JSON");
    assert_eq!(payload["data"]["workspaces"][0]["name"], "daily");
    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(requests[0].method, "GET");
    assert_eq!(requests[0].target, "/workspaces");
    assert_eq!(header(&requests[0], "X-Qtcloud-Work-Token"), "test-token");
}

#[test]
fn category_list列工作区类别() {
    let fix = Fixture::new("category-list");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        if request.method == "GET" && request.target == "/workspaces/daily/categories" {
            Reply::json(
                200,
                json!({"categories":[{"name":"journal"},{"name":"report"}]}),
            )
        } else {
            Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}}))
        }
    });

    let out = run_artifact(&fix, &provider.base, &["category", "list"]);
    assert!(out.ok(), "{}", out.crop());
    assert!(out.stdout().contains("journal"), "{}", out.crop());
    assert!(out.stdout().contains("report"), "{}", out.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 1);
    assert_eq!(requests[0].target, "/workspaces/daily/categories");
}

#[test]
fn artifact_move跨工作区搬运与预演() {
    let fix = Fixture::new("artifact-move");
    write_identity(&fix, "daily");
    let provider = FakeProvider::start(|request| {
        match (request.method.as_str(), request.target.as_str()) {
            ("GET", PATH) => Reply::body(200, CONTENT, "\"e1\""),
            ("GET", "/workspaces/archive/categories/report/artifacts/review-ui-shot-v2.md") => {
                Reply::json(
                    404,
                    json!({"error":{"code":"not_found","message":"产物不存在"}}),
                )
            }
            ("PUT", "/workspaces/archive/categories/report/artifacts/review-ui-shot-v2.md") => {
                Reply::json(
                    200,
                    json!({"name":"review-ui-shot-v2.md","size":CONTENT.len(),"etag":"\"e2\"","updatedAt":"2026-12-19T10:00:00Z"}),
                )
            }
            ("DELETE", PATH) => Reply::json(204, json!({})),
            _ => Reply::json(404, json!({"error":{"code":"not_found","message":"没有"}})),
        }
    });

    let dry = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "move",
            "report/review-ui-shot-v2.md",
            "--to",
            "archive",
            "--dry-run",
        ],
    );
    assert!(dry.ok(), "{}", dry.crop());
    assert!(dry.crop().contains("预演"), "{}", dry.crop());
    assert!(provider.requests().is_empty(), "--dry-run 不该发请求");

    let moved = run_artifact(
        &fix,
        &provider.base,
        &[
            "artifact",
            "move",
            "report/review-ui-shot-v2.md",
            "--to",
            "archive",
        ],
    );
    assert!(moved.ok(), "{}", moved.crop());
    assert!(moved.crop().contains("已移动产物"), "{}", moved.crop());
    let requests = provider.requests();
    assert_eq!(requests.len(), 4, "读源、看目标、写目标、删源");
    assert_eq!(
        (requests[0].method.as_str(), requests[0].target.as_str()),
        ("GET", PATH)
    );
    assert_eq!(
        (requests[1].method.as_str(), requests[1].target.as_str()),
        (
            "GET",
            "/workspaces/archive/categories/report/artifacts/review-ui-shot-v2.md"
        )
    );
    assert_eq!(
        (requests[2].method.as_str(), requests[2].target.as_str()),
        (
            "PUT",
            "/workspaces/archive/categories/report/artifacts/review-ui-shot-v2.md"
        )
    );
    assert_eq!(requests[2].body, CONTENT);
    assert_eq!(
        (requests[3].method.as_str(), requests[3].target.as_str()),
        ("DELETE", PATH)
    );
}
