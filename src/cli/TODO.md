# cli TODO（预发布版本规划）

> **文件分工与固定规则**：本文件规划 CLI 的**预发布版本**（alpha / beta 批次）与实现任务；正式版规划见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)；业务纪律、破坏性边界、验收闸门与授权边界见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 当前基线

- 正式最新：`cli/v0.1.0`。
- 预发布最新：`cli/v0.1.1-beta.2`（`Cargo.toml` 版本同名）；已接 provider `/chat*`、`/workspaces*`、产物与鉴权命令。
- 下一预发布号：`cli/v0.1.1-beta.3`（基础收口）→ `cli/v0.1.1-beta.4`（表单与记录资源命令）→ `cli/v0.1.1-beta.5`（远端装载、错误映射与契约冻结）→ 正式 `cli/v0.1.1`（待用户发令）。`cli/v0.1.1` 未切正式版，新能力续 `v0.1.1` 的 beta 序列，不另起 `v0.1.2`。
- 本地工作流、工单、判据、材料与位置装载仍在本地文件驱动，不依赖服务。
- 验收闸门见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## cli/v0.1.1-beta.3（支撑正式版 v0.1.1）

- [ ] 逐条核对并落地 [cli 开发指南](../../docs/dev-guide/cli.md) 的整改清单中尚未完成项：统一 `--help` 与 `help` 的产品名；导览单列“单条命令”（`chat`、`health`、`help`）；`order done` 一句话补 `<名字> <步骤>`；`--dry-run` 注明只对写动作生效；通用选项按帮助分组排在子命令选项之后。
- [ ] 帮助里的接口参考路径从源码相对路径换成在线地址（若在线地址尚未就绪，保留源码路径并在帮助与 README 说明；二选一落地并测试）。
- [ ] 核对 `src/cli/docs/api-references/` 覆盖全部子命令与动作，更新 `index.md` 与 README/CHANGELOG；本批次不新增表单命令，只完成现有命令面的文档与契约测试。
- [ ] 保持 `chat` 为单一动作、不恢复对话 CRUD；保持 `document list` 现状，拆分留给后续 minor 并按迁移表处理；不改本地装载语义与 `--json` 信封。
- [ ] 跑齐现有测试与校验脚本，整理 `cli/v0.1.1-beta.3` 与正式 `v0.1.1` 候选证据；正式 tag 与 crates.io 发布由用户发令。

## cli/v0.1.1-beta.4（表单与记录资源命令）

- [ ] 新增 `form` 资源：`form list`（`GET /forms`）、`form get <表单>`（`GET /forms/{formId}`）、`form create --from <文件>`（`POST /forms`，字段定义从 JSON/YAML 文件读入，沿用文档导入约定）、`form update <表单> --from <文件>`（`PATCH /forms/{formId}`，全量替换字段）。
- [ ] 非 CRUD 白名单新增 `form publish <表单>`（`POST /forms/{formId}/publish`）与 `form close <表单>`（`POST /forms/{formId}/close`）；发布无字段、草稿关闭、404 等错误映射到退出码 1 与可读提示。
- [ ] 写动作 `form create` / `form update` 支持 `--dry-run`；`--json` 信封保持 `ok/lines/columns/rows/data`，退出码保持 0/1；导览与 `help` 补 `form` 分组及白名单。
- [ ] 新增 `record` 资源：`record list <表单>`（分页参数沿用 provider 的 `limit` / `cursor`）、`record get <表单> <记录>`、`record delete <表单> <记录>`（写动作支持 `--dry-run`）。
- [ ] 非 CRUD 白名单新增 `record export <表单>`（支持 `--format csv|jsonl` 与 `--out <文件>`；默认格式与导出顺序按接口参考执行，CSV/JSONL 原样落盘或输出）。
- [ ] 假 provider 测试覆盖：表单 list/get/create/update/publish/close、记录 list/get/delete/export、`--json` 信封、退出码、`--dry-run`、404/409/400 错误映射。

## cli/v0.1.1-beta.5（远端装载、错误映射与契约冻结）

### 远端装载（工作区与产物）

- [ ] 增加 `--remote` 远端装载模式：工作区身份读 `GET /workspaces/{workspace}`，`id/name/title/description/created_at/updated_at` 与本地 `workspace.yaml` 同名同义；`--remote` 下不再本地开账。
- [ ] 远端产物读写走 `/workspaces/{workspace}/categories/{category}/artifacts*`；`PUT` 带 `If-Match`，`409` 冲突时重读再定、不覆盖；单产物超 16 MiB 报错指回 provider 限制。
- [ ] 远端装载不改本地默认行为；本地工作流/工单仍可独立工作；补切换与失败提示测试。

### 文档与契约

- [ ] 新增接口参考 `src/cli/docs/api-references/form.md` 与 `record.md` 并在 `index.md` 登记；更新 README 命令表、导览、`help` 分组与 `CHANGELOG.md`（`0.1.1-beta.4/beta.5`）。
- [ ] 记录删除幂等 204、表单/记录 404、导出格式非法 400、分页游标不合法 400 等错误码映射与退出码测试；`validate-usecases.sh` 与契约测试同步。
- [ ] 契约冻结：`form` / `record` 命令名、参数、输出信封与退出码固化；只修缺陷；整理正式 `v0.1.1` 候选证据，正式 tag 与发布由用户发令。

## 预发布节奏

- `cli/v0.1.1-beta.3`：现有 beta.2 收口（帮助、文档、契约测试）。
- `cli/v0.1.1-beta.4`：表单与记录资源命令、假 provider 测试、接口参考初稿。
- `cli/v0.1.1-beta.5`：远端装载、错误映射、契约冻结与文档收口，支撑正式 `v0.1.1`。
