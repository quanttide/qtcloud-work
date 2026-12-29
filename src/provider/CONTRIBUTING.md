# provider CONTRIBUTING

provider 的固定规则；正式版见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级固定规则见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 规划文件分工

- 本文件：provider 固定规则（规划分工、业务与安全纪律、破坏性边界、验收闸门）。
- [ROADMAP.md](ROADMAP.md)：只写 provider 正式版业务结果、正式版序列与准入。
- [TODO.md](TODO.md)：只写 provider 预发布版本规划（alpha / beta 批次）与实现任务。
- 产品与接口文档是规格：[form 开发指南](../../docs/dev-guide/form.md)、[table 开发指南](../../docs/dev-guide/table.md)、[provider 接口参考](../../docs/api-references/provider.md)。

## 规划正本关系

本文件是 provider 固定规则；正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级约束见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。接口细节见 [provider 接口参考](../../docs/api-references/provider.md)。分歧以用户最新拍板与已发布 tag 为准。

## 业务与安全纪律（provider 侧不可让步项）

1. **表单与表格只有两个核心对象**：一份表单对应一张表格；表格随表单创建，不引入 Database、Dataset、View；不提供独立表格增删改。
2. **公开填写不滥用服务令牌**：`/public/forms/*` 不挂服务 JWT 中间件，以填写令牌作为访问凭据；令牌不可猜测且不出现在日志；管理接口仍须服务 JWT。
3. **记录对象是事实来源**：表格元信息与索引只是可重建缓存；字段修改不改写历史记录；删除记录删除其引用附件。
4. **数据最小化与最小披露**：公开读取只返回表单与字段定义；不返回内部令牌、服务凭据与导出所需的内部统计。
5. **兼容增量优先**：`/workspaces*`、`/assistant/*`、`/chat*` 的路径、请求体、响应与错误码不改；新能力走可选字段与新增端点；破坏性变更留 `v0.2.0`。
6. **对象存储优先**：MVP 沿用 file/oss 双驱动，不引入数据库；独立索引服务只替换查询实现，不改上层对象模型。

## 破坏性边界（留 `v0.2.0`，启动需用户确认）

- 引入租户/用户身份并改变现有服务 JWT/资源寻址；
- 把表格查询切换为独立索引服务并改变索引/元信息数据布局；
- 删除表单及其级联清理规则改变；
- 现有 `/workspaces*`、`/chat*`、`/assistant/*` 的兼容性破坏；
- 附件存储或链接令牌模型的不兼容重构。

新增 `/forms*`、`/public/forms/*`、表格记录与导出端点、附件端点与文档均为兼容增量，走 `v0.1.x`。

## 验收闸门

```bash
cd src/provider
gofmt -l . && go vet ./... && go test ./...
```
