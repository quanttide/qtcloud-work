# qtcloud-work lite（办公云 Lite）

办公云 Lite 是办公云的轻量使用入口：**以助理为入口，以空间为成果**。界面只有三个一级——助理、空间、我的。

- 域名：`lite.work.cloud.quanttide.com`（CDN → OSS 桶 `qtcloud-work-lite`）
- 部署：`.github/workflows/deploy-lite.yml`，推 `lite/*` tag 触发；基础设施见 `manifests/terraform/lite.tf`
- 产品边界与接口：[开发指南](../../docs/dev-guide/lite.md)、[页面描述](../../docs/api-references/lite.md)、[用户指南](../../docs/user-guide/lite.md)、[产品定位](../../docs/intro/lite.md)

## 页面

- **助理**：对话列表、对话与消息、按需添加工作区上下文、查看成果、写回空间
- **空间**：工作区列表（最近更新异步补充）、新建工作区（确认名称）、工作区内容分组、只读内容阅读
- **我的**：关于 Lite（版本）、高级设置里的服务连接（服务地址、令牌、诊断连接）

Lite 不提供：系统构成图、工作区编辑与删除、内容创建表单、正文编辑与删除、变更逐项详情、健康状态主界面入口。完整管理与技术诊断交给 Studio。

## 目录

- `src/App.tsx`：路由栈与三个一级外壳
- `src/routes.ts`：页面路由类型
- `src/api/client.ts`：provider 接口封装、SSE 解析、本地连接配置与错误文案映射
- `src/pages/`：各页面
- `src/components/`：页头、底部导航、错误提示
- `src/lib/format.ts`：时间与标题格式化

## 契约

- 对话走 `/chat*` 与 SSE；工作区上下文是单条消息属性，发送后清除、下一条默认不继承。
- 空间走 `/workspaces*` 的读接口与 `POST /workspaces`；不使用工作区 `PATCH` / `DELETE`，不使用产物 `PUT` / `DELETE` 与 `If-Match`。
- 内容分组只作列表分组标题；provider 的 `category` 字段保持不变。
- 写回状态由 `changes` 与请求结果决定：非空待写回、成功已写回、失败待重试；写回幂等，写回前不做内容预览。
- 连接配置存本地 `localStorage`（键 `qtcloud-work-lite.connection`），令牌默认隐藏，请求时放 `X-Qtcloud-Work-Token` 头；默认服务地址 `https://api.quanttide.com/qtcloud-work`。

## 开发与验收

```bash
npm ci
npm run dev
npm test && npm run lint && npm run build
```

测试：`src/App.test.tsx` 覆盖页面主链路，`src/api/client.test.ts` 覆盖 SSE 解析与错误映射。
