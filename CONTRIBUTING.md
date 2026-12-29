# qtcloud-work CONTRIBUTING

办公云的协作与固定规则。`ROADMAP.md` 只写正式版规划，`TODO.md` 只写预发布版本规划；两者共用的规划约定、准入规则、工程闸门与发布纪律集中在本文件。

## 规划文件分工

- [ROADMAP.md](ROADMAP.md)：正式版规划，只写业务目标、正式版业务结果、正式版序列与准入；不写技术实现任务与预发布排期。
- [TODO.md](TODO.md)：预发布版本规划（alpha / beta / rc 批次）、技术实现分解、工程闸门与跨端待办引用。
- 各端 `src/<scope>/ROADMAP.md` 与 `src/<scope>/TODO.md` 遵循同一分工；端内固定规则在 `src/<scope>/CONTRIBUTING.md`。
- 产品与接口文档是规格：表单、表格、Provider、Studio、Lite 的定位、用户指南、开发指南与接口参考以 `docs/` 为准；实现与文档不一致时先对齐再改代码。

## 协作约定

遵循 [AGENTS.md](AGENTS.md)：措辞严格使用既有术语；决策思路写入开发者文档，按“背景 / 选项 / 影响 / 建议”梳理；`TODO.md` 只列可直接动手的事项；文件夹与命名由用户定，发现名不副实先说明，不自行改名。

## 规划正本关系

本文件是仓内**固定规则**正本；[ROADMAP.md](ROADMAP.md) 是正式版规划正本，[TODO.md](TODO.md) 是预发布版本规划正本；各 scope 的规划文件以本文件为根级约束。已发布 tag 与 `CHANGELOG.md` 是事实基线；分歧以用户最新拍板与已发布 tag 为准，并在下一轮对齐。

## 授权边界

已授权调整各 scope 的 ROADMAP/TODO（规划层）。本文件的版本号与预发布批次是**建议**；预发布批次本地闸门绿并完成实现后**总是走发布流程**（提交、打预发布 tag、推送分支与 tag 触发发布链），不另等发令；正式版本字段、正式 tag 与正式版发布须用户发令。

## 正式版准入（业务与承诺）

一个候选版本满足以下条件才由用户决定切正式：

1. **业务结果由测试客观验收**：业务动作可由自动化测试或端到端用例复现，覆盖正常路径、权限边界、错误态与脏数据；发布后按业务验收观察真实使用结果。
2. **契约可承诺**：接口、字段、错误码、命令面与存储格式冻结，后续只做兼容增量；破坏性变更压到 `v0.2.0`。表单与表格的契约以 `docs/api-references/provider.md`、`docs/dev-guide/form.md`、`docs/dev-guide/table.md` 为准。
3. **安全与隐私成立**：管理接口走服务 JWT；公开填写只凭不可猜测的填写令牌；附件不能跨表单引用；填写令牌、服务凭据不出现在日志；表单与表格不泄漏内部错误。
4. **版本事实一致**：各端版本字段、tag、CHANGELOG、README 与产品文档为同一号；部署配置与域名、桶、CDN 回读一致。
5. **发布经发令**：正式版发布（正式版本字段、正式 tag、正式版生产部署与线上回读）须用户发令；预发布完成后按“预发布节奏”第 6 条走发布流程。agent 可把版本推进到满足前四条并给出证据。

## 跨版本业务纪律

1. **一份表单一张表格**：不引入 Database、Dataset、View 等额外对象；表格随表单自动产生，不单独创建、不单独设计列。
2. **Lite 不承载管理价值**：表单管理、表格查看、删除与导出归 Studio；Lite 负责助理、空间与公开填写，不扩展成第二个工作台。
3. **对象存储优先**：MVP 使用对象存储保存表单、表格元信息、记录与附件，记录对象为事实来源；独立索引服务只替换查询实现，不改上层对象模型。
4. **公开填写不要求登录**：公开填写页面不读取填写者本地服务连接，不使用服务 JWT，只使用填写链接中的令牌。
5. **版本号归用户**：本文件所有号为建议；agent 不自行改正式版本字段、不打正式 tag；预发布完成后按本文件“预发布节奏”第 6 条走发布流程。

## 预发布节奏

1. **版本号按序逐号前进**：每端从当前基线 tag 的下一号开始，同一基底内 alpha → beta → 正式；当前在办版本未切正式版前，新能力续当前版本的 alpha/beta 序列，不另起下一个版本号；下一基底版本在前一正式版由用户发令切出后再进入；不跨批、不跳预发布号，也不补发已跳过的正式号。
2. **alpha**：契约、字段、端点、页面与命令在真实代码中迭代；每个 alpha 本地闸门绿，可本地回读核心路径；不承诺稳定。
3. **beta**：契约冻结，只修缺陷与体验；表单/表格接口、公开接口与命令面以接口参考为准；完成正式业务验收所需证据。
4. **rc（可选）**：只修阻塞、冻结回归；是否设置由发布风险与用户决定。
5. **正式**：满足“正式版准入”的准入，由用户发令切正式；agent 不自行改正式版本字段、不打正式 tag。
6. **预发布完成即走发布流程**：完成一个预发布（本地闸门绿、CHANGELOG/TODO/README 版本事实一致）后总是提交、打 `<scope>/v<预发布号>` tag 并推送分支与 tag，触发对应发布链；不等额外发令。正式版仍须用户发令。

## 工程闸门

本地闸门（每次改对应端都跑）：

```bash
# provider
cd src/provider && gofmt -l . && go vet ./... && go test ./...

# cli
cd src/cli && cargo fmt --check && cargo clippy --all-targets --locked -- -D warnings \
  && cargo test --locked && sh scripts/validate-usecases.sh \
  && sh scripts/validate-line-count.sh && sh scripts/validate-changelog.sh

# lite
cd src/lite && npm ci && npm test && npm run lint && npm run build

# studio
cd src/studio && flutter analyze && flutter test && sh scripts/parity.sh

# 根端到端
python3 -m pytest
```

## 阻塞缺陷（命中即不得切对应正式版）

- 管理接口无服务 JWT、scope 不足或过期令牌仍返回成功。
- 公开填写接口错误要求服务 JWT，或填写令牌/服务凭据出现在日志、错误消息与响应中。
- 表单状态流错误：草稿可以提交、关闭后仍能提交、重新发布更换填写链接、删除记录后记录数量与导出不一致。
- 字段修改后历史记录被改写/丢失；记录列表排序、分页游标或导出顺序/表头与接口参考不符。
- 附件可跨表单引用、删除记录未清理附件、超限附件仍被保存。
- Studio 表单编辑/发布/表格查看主链路不可用；Lite 公开填写页需要登录或读取本地服务连接令牌；CLI 表单/记录命令破坏现有 `--json` 信封与退出码。
- 版本字段、tag、CHANGELOG、README、文档与线上部署不是同一版本事实。

## 发布与平台事项

- 发布链：CLI 走 `cli/v*` tag（crates.io、GitHub Release）；Studio 走 `studio/v*` tag（OSS + CDN）；provider 走 `provider/v*` tag（FC 镜像 + terraform）；Lite 走 `lite/v*` tag（OSS + CDN）。工作流见 `.github/workflows/`。
- 基础设施：provider 桶 `qtcloud-work-provider`；Lite 桶 `qtcloud-work-lite` 与域名 `lite.work.cloud.quanttide.com`；Studio 桶 `qtcloud-work-studio` 与域名 `work.cloud.quanttide.com`；基础设施在 `manifests/terraform/provider.tf`、`lite.tf`。
- provider 表单能力沿用现有存储驱动；填写链接的公开地址由部署配置决定，Lite 按 `link` 解析令牌，不把链接路径写进接口契约。
- MVP 已知未做项：`Idempotency-Key` 未实现；表单不按租户分目录；无独立索引服务；Studio 发布线未开；表单删除不在 MVP。它们不阻塞根 `v0.1.0` 业务验收，进入 `v0.2.0` 或后续版本处理。
