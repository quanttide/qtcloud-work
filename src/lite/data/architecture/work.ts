import type { Architecture } from '../../src/models/architecture'

// 事实来源：本仓 src/cli/src/health.rs（默认基址 api.quanttide.com/qtcloud-work）、
// src/studio/lib/repositories/local/dispatch.dart（同一个基址）、
// src/provider/README.md（路由、令牌头、qtcloud-pi 依赖）、
// manifests/terraform/README.md（FC 函数 qtcloud-work-prod 与桶 qtcloud-work-provider）、
// .github/workflows/release-studio.yml（工作台域名 work.cloud.quanttide.com）、
// .github/workflows/deploy-lite.yml（本站域名 lite.work.cloud.quanttide.com）。
// 守卫见 tests/architecture-source.test.ts。
// 文案口径：办公云里三样东西有正式叫法——工作区、类别、产物；端位叫命令行工具 / 工作台 / 服务端。
// 存储桶与服务端同名（qtcloud-work-provider），按 qtcloud-code lite 的口径不把存储画进图。
const work: Architecture = {
  system: 'work',
  title: '量潮办公云',
  asOf: '2026-12-19',
  diagrams: [
    {
      id: 'work',
      title: '量潮办公云：四层依赖',
      question: '只靠分层：上面调下面，层内并列不画线',
      columns: [
        { key: 'clients', label: '谁在用' },
        { key: 'entry', label: '从哪进' },
        { key: 'core', label: '谁在干活' },
        { key: 'platform', label: '背后靠谁' },
      ],
      nodes: [
        {
          id: 'cli',
          column: 'clients',
          name: '命令行工具（qtcloud-work）',
          detail: '在终端里读写工作区与产物的入口',
          meta: 'cli/v* · crates.io',
        },
        {
          id: 'studio',
          column: 'clients',
          name: '工作台（qtcloud-work Studio）',
          detail: '在浏览器里对话、看产物的图形入口',
          meta: 'work.cloud.quanttide.com',
        },
        {
          id: 'lite',
          column: 'clients',
          name: '办公云 Lite（qtcloud-work-lite）',
          detail: '手机上读懂办公云由什么组成',
          style: 'dashed',
          meta: 'lite.work.cloud.quanttide.com',
        },
        {
          id: 'gateway',
          column: 'entry',
          name: '公共 API 网关（quanttide-api）',
          detail: '外部请求统一从这里按前缀转给服务端',
          meta: '前缀 /qtcloud-work · api.quanttide.com',
        },
        {
          id: 'provider',
          column: 'core',
          name: '办公云服务端（qtcloud-work-provider）',
          detail: '管工作区与产物，也能带着工作区对话',
          style: 'accent',
          meta: 'Go · FC 函数 qtcloud-work-prod',
        },
        {
          id: 'pi',
          column: 'platform',
          name: 'Agent 沙箱（qtcloud-pi）',
          detail: '对话时拿工作区资料干活，结果写回产物',
          meta: 'FC 内网 HTTP 触发器',
        },
      ],
    },
  ],
}

export default work
