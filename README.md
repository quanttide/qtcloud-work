# qtcloud-work

量潮办公云——办公云服务。

## 仓库目录

```
qtcloud-work/
├── .github/workflows/    # release-cli / release-studio / deploy-provider / deploy-lite：tag 触发的发布与部署
├── manifests/terraform/  # provider（FC + 桶）与 lite（桶 + CDN + DNS）的基础设施
└── src/
    ├── cli/              # 命令行工具（Rust）：provider API 的 AI/脚本入口
    ├── lite/             # 轻量办公客户端（Vite + React）：助理 / 空间 / 我的
    ├── provider/         # 服务端（Go）：工作区 API，file / oss 双存储驱动
    └── studio/           # 工作台（Flutter Web）：办公云的图形界面入口
```

## 规划与文档

- [正式版本规划](ROADMAP.md)：业务目标、正式版业务结果与版本序列
- [预发布版本规划](TODO.md)：alpha / beta 批次、技术实现分解与跨端验收
- [固定规则](CONTRIBUTING.md)：规划文件分工、正式版准入、工程闸门与发布纪律
- 产品文档：[表单介绍](docs/intro/form.md)、[表格介绍](docs/intro/table.md)、[表单用户指南](docs/user-guide/form.md)、[表格用户指南](docs/user-guide/table.md)、[表单开发指南](docs/dev-guide/form.md)、[表格开发指南](docs/dev-guide/table.md)
- 接口参考：[provider](docs/api-references/provider.md)、[studio](docs/api-references/studio.md)、[lite](docs/api-references/lite.md)
- 各端自己的规划与规则见 `src/provider/`、`src/cli/`、`src/lite/`、`src/studio/` 下的 `ROADMAP.md`、`TODO.md`、`CONTRIBUTING.md`

## 发布

CLI 以 `cli/vX.Y.Z` 标签触发发布：先校验版本与变更记录，再构建三平台二进制、挂到 GitHub Release、发布到 crates.io。

```bash
git tag cli/v0.1.0 && git push origin cli/v0.1.0
```

工作台以 `studio/vX.Y.Z` 标签触发发布：构建 Flutter Web 版，发布到 OSS 桶 `qtcloud-work-studio` 并刷新 CDN `work.cloud.quanttide.com`。

```bash
git tag studio/v0.1.0 && git push origin studio/v0.1.0
```

服务端以 `provider/vX.Y.Z` 标签触发发布：先跑 go vet/test，再构建镜像推 ACR，最后 terraform apply 到阿里云 FC（桶 `qtcloud-work-provider`）。

```bash
git tag provider/v0.1.0 && git push origin provider/v0.1.0
```

轻量办公客户端 Lite 以 `lite/vX.Y.Z` 标签触发部署：构建 Vite 静态站，上传 OSS 桶 `qtcloud-work-lite` 并刷新 CDN `lite.work.cloud.quanttide.com`。

```bash
git tag lite/v0.1.0 && git push origin lite/v0.1.0
```

## 许可

[CC BY 4.0](LICENSE)
