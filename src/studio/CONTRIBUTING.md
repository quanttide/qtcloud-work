# studio CONTRIBUTING

studio 的固定规则；正式版见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级固定规则见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 规划文件分工

- 本文件：studio 固定规则（规划分工、业务与体验纪律、破坏性边界、验收闸门）。
- [ROADMAP.md](ROADMAP.md)：只写 studio 正式版业务结果、正式版序列与准入。
- [TODO.md](TODO.md)：只写 studio 预发布版本规划（alpha / beta 批次）与实现任务。
- 产品与接口文档是规格：[studio 接口参考](../../docs/api-references/studio.md)、[form 开发指南](../../docs/dev-guide/form.md)、[table 开发指南](../../docs/dev-guide/table.md)；工程现状见 [开发路线图](docs/dev-guide/roadmap.md)。

## 规划正本关系

本文件是 studio 固定规则；正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级约束见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。页面与交互规格见 [studio 接口参考](../../docs/api-references/studio.md)，产品边界见 [form 开发指南](../../docs/dev-guide/form.md) 与 [table 开发指南](../../docs/dev-guide/table.md)。分歧以用户最新拍板与已发布 tag 为准。

## 业务与体验纪律

1. **图形界面不复制 Lite**：完整编辑、管理、诊断在 Studio；Lite 保持轻量入口与公开填写，不把管理界面搬过去。
2. **表单与表格自动关系不变**：表格随表单产生，不在 Studio 单独创建表格或单独编辑列；字段删除不破坏历史记录。
3. **记录只读为主**：Studio 不编辑记录内容，只提供查看、删除与导出；填写者更正时重提后再删除错误记录。
4. **接口优先**：Studio 表单与表格操作走 provider 管理接口，不另起一套存储或直连桶；错误映射为可理解提示。
5. **用户可见语言**：不展示状态码、ETag、内部错误码等技术词；确认删除、关闭等不可逆动作前给出说明。
6. **版本号归用户**：所有号都是建议；正式 tag、Web 构建发布、CDN 刷新由用户发令。

## 破坏性边界（留 `studio/v0.2.0`，启动需用户确认）

- 增加身份登录/租户与角色体系，改变现有工作台入口；
- 改变任务、流程、设置三屏的主要信息架构；
- 删除表单或改变表单与表格的级联规则；
- 直接读写 provider 之外的存储，或绕过 provider 接口改变数据布局；
- 移除既有与 CLI 对表的本地文件能力和 `parity.sh` 保障。

新增表单模块与表单/表格页面为兼容增量，走 `studio/v0.1.x`。

## 验收闸门

```bash
cd src/studio
flutter analyze && flutter test
sh scripts/parity.sh
```
