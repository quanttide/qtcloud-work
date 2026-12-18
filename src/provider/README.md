# provider · 工作云服务端

量潮知识工作云的服务端（Go），按《量潮知识工作规范》的领域模型提供工作区 API。当前实现工作台下的工作区读写与子资源列表，数据落本地文件，只依赖标准库。

## 运行

```bash
# 开发：file 驱动
LISTEN_ADDR=:8080 QTCLOUD_WORK_STORE_DRIVER=file QTCLOUD_WORK_STORE_PATH=data go run ./cmd/server

# 生产：oss 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_WORK_STORE_DRIVER=oss \
QTCLOUD_WORK_STORE_PATH=qtcloud-work-provider \
QTCLOUD_WORK_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTCLOUD_WORK_OSS_ACCESS_KEY_ID=... \
QTCLOUD_WORK_OSS_ACCESS_KEY_SECRET=... \
go run ./cmd/server
```

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_WORK_STORE_DRIVER` | `file` | 存储驱动：`file` 或 `oss` |
| `QTCLOUD_WORK_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_WORK_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_WORK_OSS_ACCESS_KEY_ID` / `_SECRET` | 无 | oss 驱动凭据 |

## 接口

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查：`{"status":"ok","driver":"file|oss"}` |
| GET | `/workbenches/{workbench}/workspaces` | 列出工作台下的工作区，按 `name` 升序 |
| POST | `/workbenches/{workbench}/workspaces` | 创建工作区：请求体 `name`、`title`（必填）、`description`（可选）；`id`、`created_at`、`updated_at` 由服务端生成，请求里带了回 `400`；重名回 `409` |
| GET | `/workbenches/{workbench}/workspaces/{workspace}` | 读取一个工作区 |
| PATCH | `/workbenches/{workbench}/workspaces/{workspace}` | 更新 `title` 或 `description`；`name` 不可改 |
| GET | `/workbenches/{workbench}/workspaces/{workspace}/{materials\|workflows\|worktasks\|artifacts}` | 列出工作区下的对象；支持 `limit`（默认 100，上限 1000）与 `cursor`（偏移）分页，结果多于 `limit` 时回 `next_cursor` |

工作区对象字段：`id`、`name`、`title`、`description`、`created_at`、`updated_at`；`name` 为 slug，须匹配 `^[a-z0-9][a-z0-9-]*$`，在其所属工作台内唯一。

## 数据布局

```
<数据根目录或桶>/
└── workbenches/<工作台>/workspaces/<工作区>.json             工作区
    └── workbenches/<工作台>/workspaces/<工作区>/<类>/<名>.json  子资源对象（材料 / 工作流 / 工作任务 / 产物）
```

工作区是逻辑单元，按名寻址；实现只认键里的工作台与工作区名，不依赖目录位置作为语义。

## 待补

- 工作台本身还不是独立资源（无读写端点，目前只是路径命名空间）；
- 材料、工作流、工作任务、产物只提供列表端点，写端点按规范各自的章节补；
- `Idempotency-Key` 与分页游标语义尚未按规范细化；
- 鉴权尚未接入。

## 校验

```bash
gofmt -l . && go vet ./... && go test ./...
```
