# auth

provider 访问令牌的本地配置：登录保存、退出清除、状态查看。配置文件在 `$XDG_CONFIG_HOME/qtcloud-work/config.yaml`（缺省 `$HOME/.config/qtcloud-work/config.yaml`），只存令牌，Unix 下权限 0600。

```bash
qtcloud-work auth login <令牌>
qtcloud-work auth logout
qtcloud-work auth status [--json]
```

## 动作

- `auth login <令牌>`——保存令牌到配置文件；不回显令牌。配置文件目录不存在时自动创建。
- `auth logout`——清除本地保存的令牌；如果环境变量 `QTCLOUD_WORK_TOKEN` 仍然设着，提示请求会继续优先用环境变量。
- `auth status [--json]`——显示当前基地址、令牌来源与配置文件路径，不显示令牌本身；`--json` 的 `data` 给 `{base,tokenSource,tokenConfigured,configPath}`。

令牌优先级：环境变量 `QTCLOUD_WORK_TOKEN` > 配置文件。基地址优先级：`--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关。
