# E2E-CHAT-001 · 创始人租户的默认工作空间有几个文档

## 目标

人类通过 chat 提问「创始人租户的默认工作空间有几个文档？」，chat 回答的文档数与工作区实际产出一致。

## 测试自有概念

端到端测试可以自带概念，不要求产品模型已有同名对象。本用例的「创始人租户」「默认工作空间」「文档」都由测试定义，创建与映射在夹具里完成。

| 测试概念 | 测试内定义 | 落到被测系统 |
|:--|:--|:--|
| 创始人租户 | 本次测试的租户标签 | 不写 provider 字段，只进工作区标题与测试报告 |
| 默认工作空间 | 该租户默认交付工作的唯一工作区 | 工作区 `founder-default`，`title=创始人租户的默认工作空间` |
| 文档 | 工作区里的文本产物 | 按「工作区 → 类别 → 产物」计数；Lite 里显示为「内容」 |
| chat | 人类与助理的对话 | `POST /chat` 建对话，`POST /chat/{conversationId}/messages` 发言 |

概念名可以换成「默认租户」「默认工作空间」等（例如把「创始人租户」换成「默认租户」），断言只看数量与口径；换名时夹具与问题同步改名，步骤不动。

## 被测链路

```
人类 → Lite 助理 / CLI `qtcloud-work chat`
     → qtcloud-work provider `POST /chat` 与 `POST /chat/{conversationId}/messages`
     → qtcloud-pi
```

- 人类入口二选一：Lite 助理页（浏览器）或 CLI `chat`；两者走同一组 provider 接口。
- provider 组装工作区上下文（`[工作区资料]` 与产物清单，不含正文）、把产物同步到 Agent 沙箱、透传 SSE。
- 只有 UTF-8 文本产物进入上下文；非文本产物记为未同步，不计入「文档」。

## 夹具（唯一真值）

| 项 | 值 |
|:--|:--|
| 租户标签 | 创始人 |
| 默认工作区 slug | `founder-default` |
| 默认工作区标题 | `创始人租户的默认工作空间` |
| 类别与产物 | `报告/周报.md`、`报告/月报.md`、`报告/复盘.md`、`会议/周会.md`、`会议/评审.md`、`规范/命名.md`、`规范/流程.md` |
| 文档总数 | 7（3 个类别分别 3、2、2 篇） |
| 干扰工作区 | `other-default`，标题 `其他默认工作空间`，2 篇产物；验证不跨工作区计数 |
| 产物正文 | 每篇一行 UTF-8 中文，小于 16 KiB；夹具不放大二进制产物 |

变体夹具：

| 变体 | 默认工作区产物数 | 用途 |
|:--|:--|:--|
| 基数 | 7 | 主断言 |
| 少量 | 5 | 变异校验：答案必须随夹具变化，排除硬编码 7 |
| 空区 | 0 | 边界：回答 0 或「暂无文档」，不得凭空报数 |

## 执行方式

| 方式 | 模型 | 用途 | 判定「模型答对」 |
|:--|:--|:--|:--|
| 确定性执行 | pi 替身 | 本仓 CI；验证上下文组装、产物同步、SSE、消息历史与答案传递 | 否 |
| 真实模型执行 | 真实 qtcloud-pi | 验收；验证中文理解与回答口径 | 是 |

两种方式共用同一份夹具、同一句问题和同一组数字断言。确定性执行不能替代真实模型执行：替身按上下文机械计数，只说明「资料到位时答案可以正确」，不说明模型一定答对。

## 前置条件

### 共同

- 临时数据目录一份；不写 `src/provider/data`。
- CLI 一律带临时 `XDG_DATA_HOME` / `XDG_CONFIG_HOME`，避免读到真实账本。
- provider 不配置身份云公钥，走过渡期静态令牌。

### 确定性执行

- Go 工具链可构建 `src/provider`；Rust 工具链可构建 `src/cli`。
- 两个空闲端口：provider 与 pi 替身各一个。

| 变量 | 值 |
|:--|:--|
| `LISTEN_ADDR` | `127.0.0.1:<provider 端口>` |
| `QTCLOUD_WORK_STORE_DRIVER` | `file` |
| `QTCLOUD_WORK_STORE_PATH` | `<临时数据目录>` |
| `QTCLOUD_WORK_TOKEN` | `e2e-test-token` |
| `QTCLOUD_PI_BASE_URL` | `http://127.0.0.1:<替身端口>` |

CLI：

| 变量 | 值 |
|:--|:--|
| `QTCLOUD_WORK_API_BASE_URL` | `http://127.0.0.1:<provider 端口>` |
| `QTCLOUD_WORK_TOKEN` | `e2e-test-token` |

### 真实模型执行

- 测试环境可达真实 qtcloud-pi，`QTCLOUD_PI_BASE_URL` 指向它。
- 其余 provider 与 CLI 变量同上；工作区与产物落在隔离环境（临时目录或专用测试桶）。
- 测试 Agent 尽量用温度 0，减少措辞波动。

## pi 替身契约（确定性执行）

替身只实现 provider 用到的接口，记录收到的每一次请求：

| 方法 | 路径 | 行为 |
|:--|:--|:--|
| POST | `/agents` | 回 `201` 与 `{"id":"sbx-…"}` |
| PUT | `/agents/{id}/files` | 存沙箱文件，回 `204` |
| GET | `/agents/{id}/files?path=` | 回 `{path,content}`；不存在回 `404` |
| GET | `/agents/{id}/files/list?prefix=` | 回 `{files:[…]}` |
| DELETE | `/agents/{id}/files?path=` | 删文件，回 `204` |
| POST | `/agents/{id}/messages` | 从收到的消息或沙箱文件算出产物数，回 SSE |
| DELETE | `/agents/{id}` | 释放 Agent，回 `204`；不存在回 `404` |

发言回包：

```text
event: token
data: {"text":"创始人租户的默认工作空间共有 7 个文档。"}

event: done
data: {}

```

要求：

- 计数必须从 provider 注入的 `[工作区资料]` 清单或沙箱文件数得出，不得硬编码。
- 收到的消息里没有资料清单时，回「没有提供工作区上下文，无法确定文档数」，不得猜数。
- 记录原始消息，供断言检查上下文是否到位。

## 步骤

### 确定性执行（本仓 CI）

1. 起 pi 替身，记下端口与请求记录位置。
2. 按前置条件起 provider，等 `/healthz` 回 `{"status":"ok","driver":"file"}`。
3. 建默认工作区与干扰工作区：

   ```bash
   curl -sS -X POST "$BASE/workspaces" \
     -H "X-Qtcloud-Work-Token: $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"founder-default","title":"创始人租户的默认工作空间"}'

   curl -sS -X POST "$BASE/workspaces" \
     -H "X-Qtcloud-Work-Token: $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"other-default","title":"其他默认工作空间"}'
   ```

4. 用 CLI 逐个写产物（CLI 对中文类别与产物名做百分号编码）：

   ```bash
   qtcloud-work artifact create 报告/周报.md ./fixtures/报告/周报.md --workspace founder-default
   qtcloud-work artifact create 报告/月报.md ./fixtures/报告/月报.md --workspace founder-default
   qtcloud-work artifact create 报告/复盘.md ./fixtures/报告/复盘.md --workspace founder-default
   qtcloud-work artifact create 会议/周会.md ./fixtures/会议/周会.md --workspace founder-default
   qtcloud-work artifact create 会议/评审.md ./fixtures/会议/评审.md --workspace founder-default
   qtcloud-work artifact create 规范/命名.md ./fixtures/规范/命名.md --workspace founder-default
   qtcloud-work artifact create 规范/流程.md ./fixtures/规范/流程.md --workspace founder-default
   ```

5. 独立清点：`workspace list`、`category list --workspace founder-default`、逐类别 `artifact list`，确认 3 个类别、7 篇产物；`other-default` 为 2 篇。
6. 人类动作（CLI 代跑）：

   ```bash
   qtcloud-work chat '创始人租户的默认工作空间有几个文档？' \
     --workspace founder-default --json
   ```

7. 从 `data.conversation` 取对话标识，读消息历史，确认用户消息与助手消息都已落库：

   ```bash
   qtcloud-work message list "$CONVERSATION" --json
   ```

8. 检查替身记录与沙箱：资料清单含默认工作区标题、7 行产物路径与原始问题；不含 `other-default`；沙箱内默认工作区文件数为 7。
9. 变异校验：用变体夹具替换第 3、4 步的种子数据后重跑第 5 至 8 步，答案随产物数变化（5 篇回 5，空区回 0）。
10. 清理：`DELETE /chat/{conversationId}` 释放 Agent，停 provider 与替身，删临时目录。

### 真实模型执行（验收）

1. 用同一夹具建默认工作区与产物，并独立清点真值（同确定性执行的第 3 至 5 步）。
2. 人类入口二选一：
   - Lite「助理」新建对话，添加工作区上下文 `founder-default`，输入同一句问题并发送；
   - CLI 代跑，命令与确定性执行第 6 步相同，只把 provider 指向真实 pi。
3. Lite 等状态变为「已完成」并读取回复；CLI 等命令返回并取 `data.reply`。
4. 回复未给出数字时，新建对话重发一次；两次都不对才判失败，并保留两次回复原文。
5. 人工复核数字是否指向该工作区的文档总数，而不是类别数、字数或其他工作区的数量。

## 断言

| 编号 | 断言 | 适用 | 失败含义 |
|:--|:--|:--|:--|
| A1 | 工作区与产物按夹具建成：3 个类别、7 篇产物；干扰工作区 2 篇 | 两者 | 夹具没建好，后续断言无意义 |
| A2 | `chat` 退出码为 0，`--json` 信封的 `ok=true`、`data.conversation` 非空 | 两者 | 链路或鉴权失败 |
| A3 | 回复含数字 7（阿拉伯数字或中文「七」），并指向「文档/内容/产物」 | 两者 | 答案缺失或数量错误 |
| A4 | 回复里的文档总数不是 2（干扰工作区数量）或 3（类别数）；允许同时提到类别数，只要总数是 7 | 两者 | 上下文串区或口径错误 |
| A5 | `message list` 中用户消息的 `content` 等于原问题、`workspace=founder-default`；助手消息非空且含 7 | 两者 | 消息历史未落库或落错 |
| A6 | 替身收到的消息含 `[工作区资料]`、`工作区：创始人租户的默认工作空间（founder-default）`、7 行 `- workspaces/founder-default/categories/…` 与 `[用户消息]` 原文 | 确定性 | 上下文未组装或未注入 |
| A7 | 替身记录的注入清单不含 `other-default` 路径；沙箱默认工作区文件数为 7 | 确定性 | 跨工作区泄漏或同步不全 |
| A8 | 变异夹具下答案随数量变化（5 → 5，0 → 0） | 确定性 | 替身或链路在硬编码，用例无效 |
| A9 | 不带 `--workspace` 的对照组不得报出 7，应说明缺少工作区上下文 | 确定性 | 阴性对照失效，无法证明答案来自上下文 |

「正确回答」的判定是三件事同时成立：数字等于夹具真值、数字指向文档总数、数据来自默认工作区上下文。只对数字不做 A4/A6/A7，会把串区或硬编码当成通过。

Lite 入口不做 CLI 信封断言：对话完成后用 `GET /chat/{conversationId}/messages` 读用户与助手消息，替代 A2、A5 里的 `--json` 字段。

## 非确定性处理（真实模型执行）

- 允许最多两次尝试，任一次通过即通过；两次都失败才判失败。
- 只断言数字与口径，不断言措辞、句式或是否逐条列名。
- 温度尽量设 0；模型与 Agent 配置记录在测试报告里，便于复现。
- 模型把「文档」理解成「类别」或「字数」时判失败，不判「表达不清」而放过。

## 失败诊断

| 现象 | 先看 |
|:--|:--|
| 退出码非 0、`401` / `403` | `QTCLOUD_WORK_TOKEN` 是否同时设进 provider 与 CLI |
| `404 not_found` | 工作区 slug 是否与夹具一致；种子步骤是否成功 |
| 回复为空或流中断 | provider 日志、pi 是否返回 SSE |
| 回复说没有上下文 | 替身记录的原始消息里有没有 `[工作区资料]`；`--workspace` 是否传对，Lite 是否加了上下文 |
| 数字不对 | 产物是否全部 UTF-8；是否有非文本产物被排除；是否混入干扰工作区 |
| 历史缺助手消息 | provider 只把 `token` 事件文本落库；pi 是否发的是 `token` 事件 |
| 真实模型数字对但口径不对 | 人工复核回复原文；记录后判失败 |

## 已知边界

- 确定性执行验证链路与上下文，不验证真实模型的语言理解。
- 真实模型执行可能因环境或措辞波动失败；失败需先区分前置、模型与产品三层。
- 「文档」只算 UTF-8 文本产物；二进制产物不进入上下文，不在本用例口径内。
- 同一工作区内同名不同类别的产物按条目计数；夹具不制造同名歧义。
- 「创始人租户」「默认工作空间」是测试自有概念，不代表产品已实现租户模型。

## 实现落点

- `pyproject.toml`：项目元数据与 pytest 配置（`testpaths`、`pythonpath`）。
- `tests/conftest.py`：构建 provider 与 CLI，每个用例起一套隔离栈。
- `tests/support/fake_pi.py`：pi 替身，按上文契约实现并落请求记录。
- `tests/support/stack.py`：provider 启停、HTTP 夹具、CLI 代跑与消息历史读取。
- `tests/e2e/test_chat_workspace_count.py`：E2E-CHAT-001 的确定性执行；参数化 7 / 5 / 0 三组与无工作区对照组。
- CI：构建 provider 与 CLI 后执行 `python3 -m pytest`；真实模型执行进发布验收清单，不阻塞日常 CI。
