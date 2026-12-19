# provider · 工作云服务端

量潮知识工作云的服务端（Go），按《量潮知识工作规范》的领域模型提供工作区 API 与工作区对话能力。当前实现工作区与产物读写，以及面向 qtcloud-provider 的 assistant 会话接口（组装工作区上下文、同步产物到 Agent 沙箱、调用 qtcloud-pi 并透传 SSE、列出并写回产物变更）；数据落本地文件或 OSS，只依赖标准库与阿里云 OSS SDK。

## 运行

```bash
# 开发：file 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_WORK_STORE_DRIVER=file \
QTCLOUD_WORK_STORE_PATH=data \
QTCLOUD_WORK_TOKEN=dev-work-token \
QTCLOUD_PI_BASE_URL=https://3000-<sandbox-id>.cn-hangzhou-vpc.sandbox.aliyuncs.com \
go run ./cmd/server

# 生产：oss 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_WORK_STORE_DRIVER=oss \
QTCLOUD_WORK_STORE_PATH=qtcloud-work-provider \
QTCLOUD_WORK_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTCLOUD_WORK_OSS_ACCESS_KEY_ID=... \
QTCLOUD_WORK_OSS_ACCESS_KEY_SECRET=... \
QTCLOUD_WORK_TOKEN=... \
QTCLOUD_PI_BASE_URL=... \
go run ./cmd/server
```

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_WORK_STORE_DRIVER` | `file` | 存储驱动：`file` 或 `oss` |
| `QTCLOUD_WORK_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_WORK_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_WORK_OSS_ACCESS_KEY_ID` / `_SECRET` | 无 | oss 驱动凭据 |
| `QTCLOUD_WORK_TOKEN` | 无 | 工作区与 assistant 接口令牌，调用方放在 `X-Qtcloud-Work-Token` 头；未配置时不挂载这些路由 |
| `QTCLOUD_PI_BASE_URL` | 无 | qtcloud-pi 服务基址；为空时只挂载工作区接口，assistant 接口不启用 |
| `QTCLOUD_PI_TRAFFIC_TOKEN` | 无 | 可选 qtcloud-pi 沙箱流量令牌，请求时放在 `e2b-traffic-access-token` 头 |
| `QTCLOUD_PI_CREATE_TIMEOUT_SECONDS` | `120` | 创建 Agent 超时（秒） |
| `QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS` | `30` | 普通 Pi 请求超时（秒），SSE 消息不受此限制 |

## 接口

`/healthz` 公开；其余接口须带 `X-Qtcloud-Work-Token` 头。

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查：`{"status":"ok","driver":"file\|oss"}` |
| GET | `/workspaces` | 列出工作区，按 `name` 升序 |
| POST | `/workspaces` | 创建工作区：请求体 `name`、`title`（必填）、`description`（可选）；`id`、`created_at`、`updated_at` 由服务端生成；重名回 `409` |
| GET | `/workspaces/{workspace}` | 读取一个工作区 |
| PATCH | `/workspaces/{workspace}` | 更新 `title` 或 `description`；`name` 不可改 |
| DELETE | `/workspaces/{workspace}` | 删除工作区及其下全部产物 |
| GET | `/workspaces/{workspace}/categories` | 列出工作区内的类别（由产物目录推导），按名称升序 |
| GET | `/workspaces/{workspace}/categories/{category}/artifacts` | 列出类别下的产物元信息 `{name, size, etag, updated_at}` |
| GET | `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` | 读取产物正文；响应头带 `ETag` 与 `Last-Modified` |
| PUT | `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` | 写入产物正文（最大 16 MiB），支持 `If-Match` 乐观锁；冲突回 `409` |
| DELETE | `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` | 删除产物（幂等，回 `204`） |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息：请求体 `message`（必填）与可选 `workspace`；工作区产物同步到 Agent 沙箱 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}` 并注入资料清单（不含正文），成功透传 SSE |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应的 Agent 并删除会话状态；会话不存在也回 `204` |
| GET | `/assistant/sessions/{sessionId}/workspace/changes?workspace={workspace}` | 对比 Agent 沙箱文件与工作区产物，列出 `create` / `update` / `delete` 变更 |
| POST | `/assistant/sessions/{sessionId}/workspace/apply` | 请求体 `{"workspace":"…"}`，把沙箱变更写回工作区产物（单产物上限 16 MiB），返回 `{workspace, applied, changes}` |

工作区字段：`id`、`name`、`title`、`description`、`created_at`、`updated_at`；`name` 为 slug，须匹配 `^[a-z0-9][a-z0-9-]*$`。会话标识 `sessionId` 由调用方生成（qtcloud provider 的对话标识），须匹配 `^[A-Za-z0-9][A-Za-z0-9_-]*$`；本服务不保存对话消息历史，只保存 Agent 标识与工作区同步摘要。

## 数据布局

```
<数据根目录或桶>/
├── metadata.json                                                 只登记本 provider 的工作区
├── workspaces/<工作区>.json                                       工作区
│   └── workspaces/<工作区>/categories/<类别>/artifacts/<产物>       产物正文
└── assistant/sessions/<会话>.json                                会话对应的 pi Agent 与同步状态
```

`metadata.json` 记录 `schema`（`qtcloud.work/1`）、`path_rule` 与 `workspaces` 列表（名称、标题、更新时间），随工作区创建、更新、删除重写。桶只归 qtcloud-work 使用；qtcloud provider 的集合不落在此桶。

## 待补

- 材料、工作流、工作任务等其余领域对象的端点尚未实现；
- `Idempotency-Key` 尚未实现；
- 鉴权目前只有共享令牌，未接身份云 JWT。

## 校验

```bash
gofmt -l . && go vet ./... && go test ./...
```
