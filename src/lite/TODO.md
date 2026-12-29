# lite TODO（预发布版本规划）

> **文件分工与固定规则**：本文件规划 Lite 的**预发布版本**（alpha / beta 批次）与实现任务；正式版规划见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)；业务纪律、破坏性边界、验收闸门与授权边界见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 当前基线

- 当前预发布 `lite/v0.1.0-alpha.2`（`package.json`、tag `lite/v0.1.0-alpha.2`）；尚无正式 tag。
- 下一预发布号：`lite/v0.1.0-alpha.3`（公开填写页与公开客户端）→ `lite/v0.1.0-alpha.4`（附件、错误态、测试与文档）→ `lite/v0.1.0-beta.1`（基础与公开填写收口）→ 正式 `lite/v0.1.0`（待用户发令）。`lite/v0.1.0` 未切正式版，公开填写续 `v0.1.0` 序列，不另起 `v0.1.1`。
- 已有三个一级：助理、空间、我的；主链路测试见 `src/App.test.tsx`，API 与错误映射见 `src/api/client.test.ts`。
- 验收闸门见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## lite/v0.1.0-alpha.3（公开填写页与公开客户端）

### 页面与路由

- [ ] 新增公开填写路由：从 provider 返回的填写 `link` 进入，解析填写令牌；公开填写页独立于助理、空间、我的一级，不显示底部导航，不要求登录、不进入服务连接设置。
- [ ] 公开填写页不读取填写者本地保存的 `baseUrl` / `token`；使用部署配置的公开 provider 地址；请求不带 `X-Qtcloud-Work-Token` 或其他服务令牌头。
- [ ] 页面状态：已发布表单正常渲染；已关闭表单显示“表单已关闭，不再接收提交”；令牌无效或未发布显示“链接无效或表单未发布”。

### 字段与提交

- [ ] 按字段类型渲染并校验：`text`、`textarea`、`number`、`select`、`multiselect`、`date`、`file`；必填标记与字段级提示；单选/多选从选项中选择。
- [ ] `src/api/client.ts` 增加公开接口封装：公开表单读取与公开提交；不注入服务令牌；错误体仍按 `{error:{code,message}}` 解析并映射为用户提示。
- [ ] 提交调用 `POST /public/forms/{token}/submissions`，请求体 `{data:{…}}`；请求进行中禁用提交按钮；成功后显示“提交成功”，填写者不能修改已提交内容。
- [ ] `src/App.test.tsx` 与 `src/api/client.test.ts` 覆盖基础链路：成功读取渲染、必填提示、选项输入、提交成功、无服务令牌请求头、已关闭与链接无效。

## lite/v0.1.0-alpha.4（附件、错误态、测试与文档）

- [ ] 附件上传调用公开上传接口：`POST /public/forms/{token}/attachments`，multipart 提交 `fieldId` 与 `file`，单文件不超过 16 MB；上传成功后记录 `attachmentId` 并随提交值发送 `{attachmentId}`；上传失败与超限转换为可理解提示。
- [ ] 错误映射补齐：必填缺失、类型/选项错误、附件超限、提交失败、表单已关闭、字段已更新、链接无效；提交失败保留当前页面与已填内容。
- [ ] 表单字段已变化时按 `409` 提示“表单已更新，请刷新页面后重新填写”；关闭/无效分支与提交失败不丢失输入。
- [ ] 补全 `src/App.test.tsx` 与 `src/api/client.test.ts`：多选、附件上传与失败、已关闭、字段变化、提交失败保留输入、附件 multipart、无服务令牌请求头与错误映射。
- [ ] 更新 `src/lite/README.md`：页面清单补公开填写页，明确它不属于三个一级；边界补“不提供表格查看”。
- [ ] 更新 `docs/api-references/lite.md` 与 `docs/user-guide/lite.md`：补公开填写页的页面结构、入口链接、填写与错误提示；保持与 `docs/user-guide/form.md` 不冲突。
- [ ] 核对 `docs/dev-guide/lite.md` 的产品边界：公开填写页可独立进入，但管理能力仍留 Studio；补充公开接口与不读取本地连接配置的约定。
- [ ] 跑齐 `npm test`、`npm run lint`、`npm run build`；确认公开填写相关用例全绿。

## lite/v0.1.0-beta.1（基础与公开填写收口，支撑正式版 v0.1.0）

- [ ] 核对 `src/lite/README.md`、`docs/intro/lite.md`、`docs/user-guide/lite.md`、`docs/api-references/lite.md`、`docs/dev-guide/lite.md` 与当前实现一致：三个一级、成果写回状态、最近更新、连接配置与诊断、公开填写页；不留旧“系统构成图”表述。
- [ ] 核对 `CHANGELOG.md` 的 Unreleased 与 `0.1.0-alpha.2` 节，补齐未记改动；版本字段与 `lite/v0.1.0-beta.1` 对齐。
- [ ] 跑齐 `npm test`、`npm run lint`、`npm run build`；确认主链路测试覆盖三个一级、新建工作区确认、工作区上下文单条消息属性、写回状态机、服务连接与空间阅读，以及公开填写与错误映射。
- [ ] 契约冻结：三个一级、现有页面行为与公开填写页不改；只修文档与测试缺陷；整理正式 `v0.1.0` 候选证据，正式 tag、OSS 上传与刷新 CDN 由用户发令。

## 预发布节奏

- `lite/v0.1.0-alpha.3`：公开填写路由、公开客户端、字段渲染与基础提交。
- `lite/v0.1.0-alpha.4`：附件上传、错误态、完整测试与文档收口。
- `lite/v0.1.0-beta.1`：基础三个一级与公开填写收口，支撑正式 `v0.1.0`。
