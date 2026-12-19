# qtcloud-work lite（办公云一览）

办公云的只读展示站：一屏一张四层构成图——谁在用 → 从哪进 → 谁在干活 → 背后靠谁。层序即依赖方向，层内不画连线。

- 域名：`lite.work.cloud.quanttide.com`（CDN → OSS 桶 `qtcloud-work-lite`）
- 部署：`.github/workflows/deploy-lite.yml`，推 `lite/*` tag 触发；基础设施见 `manifests/terraform/lite.tf`

## 契约

- 形状：`src/models/architecture.ts`——`Diagram.columns` 定分层、`Node` 定 name（中文名 + 括号真名）/ detail（一句通俗解释，上屏第三行）/ meta（技术标识，只进悬停 `<title>`）
- 内容：`data/architecture/work.ts`，一个文件一张图
- 文案口径：端位叫命令行工具 / 工作台 / 服务端；办公云里三样东西有正式叫法——工作区、类别、产物；域名与接口只进悬停，不占正行

## 事实守卫

`tests/architecture-source.test.ts` 把图上事实钉回本仓源文件：网关前缀在 `src/cli/src/health.rs` 与 `src/studio/lib/repositories/local/dispatch.dart` 逐字命中，路由与令牌头在 `src/provider/README.md` 命中，FC 函数名与桶名在 `manifests/terraform/README.md` 命中，工作台域名在 `release-studio.yml` 命中，本站域名与桶名在 `deploy-lite.yml` 与 `manifests/terraform/variables.tf` 命中。事实全部来自本仓，不设跳过分支。

`src/models/architecture.test.ts` 锁契约：四层、核心服务一个、背后只有 Agent 沙箱、不画存储与账号系统、每节点必有通俗解释。

## 开发与验收

```bash
npm ci
npm run dev
npm test && npm run lint && npm run build
```
