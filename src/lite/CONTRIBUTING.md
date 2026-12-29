# lite CONTRIBUTING

lite 的固定规则；正式版见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级固定规则见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 规划文件分工

- 本文件：lite 固定规则（规划分工、业务与体验纪律、破坏性边界、验收闸门）。
- [ROADMAP.md](ROADMAP.md)：只写 lite 正式版业务结果、正式版序列与准入。
- [TODO.md](TODO.md)：只写 lite 预发布版本规划（alpha / beta 批次）与实现任务。
- 产品与接口文档是规格：[Lite 产品定位](../../docs/intro/lite.md)、[用户指南](../../docs/user-guide/lite.md)、[接口参考](../../docs/api-references/lite.md)、[开发指南](../../docs/dev-guide/lite.md)；表单公开填写见[表单用户指南](../../docs/user-guide/form.md)。

## 规划正本关系

本文件是 lite 固定规则；正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级约束见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。页面布局见 [接口参考](../../docs/api-references/lite.md)，产品边界见 [开发指南](../../docs/dev-guide/lite.md)。分歧以用户最新拍板与已发布 tag 为准。

## 业务与体验纪律

1. **Lite 不承载管理价值**：表单创建/编辑/发布、表格查看/删除/导出、工作区编辑删除、内容编辑删除、详细变更审查与运行诊断都留给 Studio；Lite 不扩展到第二个工作台。
2. **三个一级不膨胀**：助理、空间、我的保持不变；公开填写页是独立页面，不属于三个一级，不显示底部导航。
3. **公开填写不依赖登录与本地配置**：填写者不需要账号，不需要先配置服务连接；公开填写页不使用本地保存的服务令牌，不把服务 JWT 发给公开接口。
4. **用户可见语言**：界面不出现 Agent、ETag、状态码、鉴权头等技术词；错误转成用户能理解的提示；技术细节留在诊断与日志。
5. **版本号归用户**：Lite 版本号与正式 tag 由用户定；正式部署与 CDN 刷新需发令。

## 破坏性边界（留 `v0.2.0`，启动需用户确认）

- 增加账号、登录、个人中心或身份体系，改变“我的”的职责；
- 改变三个一级的导航结构与主要入口；
- 让公开填写页依赖服务连接或令牌；
- 把管理能力（表格查看、表单编辑、内容编辑）放进 Lite；
- 改变现有 `localStorage` 连接配置格式或令牌头，需兼容迁移。

新增公开填写页为独立页面与增量接口，走 `v0.1.x`，不改变三个一级。

## 验收闸门

```bash
cd src/lite
npm ci && npm test && npm run lint && npm run build
```
