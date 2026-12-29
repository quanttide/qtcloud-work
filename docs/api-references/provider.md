# provider

表单与表格相关的 Provider 接口参考。对象模型、存储方案与实现约定见[form 开发指南](../dev-guide/form.md)与[table 开发指南](../dev-guide/table.md)，操作步骤见[用户指南](../user-guide/form.md)与[表格用户指南](../user-guide/table.md)。工作区与对话接口沿用 provider 现有约定，不在本页重复。

## 约定

除 `/public/forms/*` 外，接口须带 `Authorization: Bearer <qtcloud-auth 服务 JWT>`，校验 `iss`、`audience`（`qtcloud-work`）与 scope（`work:provider`）；过渡期仍接受 `X-Qtcloud-Work-Token`。凭据缺失或无效回 `401`，scope 不足回 `403`。

公开填写接口不校验服务 JWT，以填写令牌作为访问凭据；填写令牌在表单首次发布时生成，客户端不解析令牌，只按填写链接原样使用。`link` 字段由 Provider 按部署配置的公开地址生成，对客户端是不透明字符串。

请求与响应使用 JSON，字段名统一 lowerCamelCase，时间使用 RFC 3339 UTC。请求体上限 1 MiB，单个附件上限 16 MiB。错误体统一为 `{"error":{"code":"…","message":"…"}}`，客户端按 `code` 分支，`message` 用于展示或记录。

| HTTP | code | 场景 |
| :-- | :-- | :-- |
| `400` | `invalid_request` | 请求体或字段校验失败、分页参数不合法、导出格式不合法 |
| `401` | `unauthorized` / `token_expired` | 服务凭据缺失、无效或过期 |
| `403` | `forbidden` | 服务令牌缺少 `work:provider` scope |
| `404` | `not_found` | 表单、记录、附件或填写令牌不存在 |
| `409` | `conflict` | 表单状态不允许该操作、表单字段已变化、附件已绑定 |
| `413` | `payload_too_large` | 请求体或附件超过上限 |
| `500` | `internal_error` | 服务端存储或序列化失败 |

接口不定义其他业务错误码；字段级校验失败的具体原因写在 `message` 中。

## 对象

对象分为表单、字段、表格、记录与附件引用。以下字段名与类型同时适用于请求体与响应体，示例只展示常用组合。

### 表单

| 字段 | 类型 | 含义 |
| :-- | :-- | :-- |
| `id` | string | 服务端生成的不透明标识 |
| `title` | string | 标题，1–200 字符 |
| `description` | string | 说明，0–1000 字符，可为空字符串 |
| `status` | string | `draft`、`published` 或 `closed` |
| `link` | string \| null | 填写链接；草稿为 `null` |
| `fields` | Field[] | 字段定义，最多 100 项，数组顺序即表格列顺序 |
| `createdAt` | string | 创建时间 |
| `updatedAt` | string | 最近更新时间 |
| `publishedAt` | string \| null | 最近一次发布时间 |
| `closedAt` | string \| null | 关闭时间；重新发布后为 `null` |

### 字段

| 字段 | 类型 | 含义 |
| :-- | :-- | :-- |
| `id` | string | 字段标识，1–64 字符，匹配 `^[A-Za-z_][A-Za-z0-9_]*$`，表单内唯一且创建后不变 |
| `label` | string | 字段名称，1–100 字符 |
| `type` | string | 字段类型 |
| `required` | boolean | 是否必填，默认 `false` |
| `options` | string[] | 选项；`select` 与 `multiselect` 必填，1–100 项且不重复；其他类型不得提供 |

| 类型 | 含义 | 提交值 |
| :-- | :-- | :-- |
| `text` | 单行文本 | 字符串，最长 500 字符 |
| `textarea` | 多行文本 | 字符串，最长 5000 字符 |
| `number` | 数字 | JSON 数字，须为有限值 |
| `select` | 单选 | 字符串，须为 `options` 之一 |
| `multiselect` | 多选 | 字符串数组，元素须为 `options` 之一且不重复 |
| `date` | 日期 | 字符串，格式 `YYYY-MM-DD` |
| `file` | 附件 | `{"attachmentId":"…"}`；落库时由服务端补全为附件引用 |

示例：

```json
{
  "id": "name",
  "label": "姓名",
  "type": "text",
  "required": true
}
```

```json
{
  "id": "role",
  "label": "身份",
  "type": "select",
  "required": true,
  "options": ["学生", "教师"]
}
```

### 表格

表格与表单一一对应，表格标识等于表单标识。表格元信息中的 `fields` 等于表单当前字段，`recordCount` 为当前记录总数。

| 字段 | 类型 | 含义 |
| :-- | :-- | :-- |
| `formId` | string | 对应表单标识，同时是表格标识 |
| `fields` | Field[] | 当前字段定义，顺序即列顺序 |
| `recordCount` | number | 记录数量 |
| `updatedAt` | string | 字段或记录最近变更时间 |

```json
{
  "formId": "fm-...",
  "fields": [
    {"id": "name", "label": "姓名", "type": "text", "required": true}
  ],
  "recordCount": 1,
  "updatedAt": "2026-12-29T10:10:00Z"
}
```

### 记录

每次提交生成一条记录。`data` 以字段标识为键；未填写且非必填的字段可以省略。

| 字段 | 类型 | 含义 |
| :-- | :-- | :-- |
| `id` | string | 服务端生成的不透明标识 |
| `formId` | string | 所属表单标识 |
| `submittedAt` | string | 提交时间 |
| `data` | object | 字段值，键为字段标识 |

附件引用对象：

| 字段 | 类型 | 含义 |
| :-- | :-- | :-- |
| `attachmentId` | string | 附件标识 |
| `name` | string | 原始文件名 |
| `size` | number | 字节数 |
| `contentType` | string | 内容类型 |

```json
{
  "id": "rec-...",
  "formId": "fm-...",
  "submittedAt": "2026-12-29T10:10:00Z",
  "data": {
    "name": "张三",
    "role": "学生",
    "proof": {
      "attachmentId": "att-...",
      "name": "报名表.pdf",
      "size": 12345,
      "contentType": "application/pdf"
    }
  }
}
```

## 状态

| 动作 | `draft` | `published` | `closed` |
| :-- | :-- | :-- | :-- |
| `publish` | 生成填写链接，变为 `published` | 幂等，链接不变 | 恢复 `published`，沿用原链接 |
| `close` | `409 conflict` | 变为 `closed` | 幂等，状态与链接不变 |

`publish` 要求表单至少有一个字段，否则回 `400 invalid_request`。发布状态只通过发布与关闭接口改变，`PATCH` 不修改状态。

## 接口概览

| 方法 | 路径 | 行为 |
| :-- | :-- | :-- |
| `POST` | `/forms` | 创建表单 |
| `GET` | `/forms` | 列出表单 |
| `GET` | `/forms/{formId}` | 读取表单 |
| `PATCH` | `/forms/{formId}` | 修改标题、说明或字段 |
| `POST` | `/forms/{formId}/publish` | 发布或重新发布表单 |
| `POST` | `/forms/{formId}/close` | 关闭表单 |
| `GET` | `/forms/{formId}/table` | 读取表格元信息 |
| `GET` | `/forms/{formId}/table/records` | 分页列出记录 |
| `GET` | `/forms/{formId}/table/records/{recordId}` | 读取一条记录 |
| `DELETE` | `/forms/{formId}/table/records/{recordId}` | 删除一条记录 |
| `GET` | `/forms/{formId}/table/export` | 导出记录 |
| `GET` | `/forms/{formId}/attachments/{attachmentId}` | 读取附件正文 |
| `GET` | `/public/forms/{token}` | 公开读取已发布表单 |
| `POST` | `/public/forms/{token}/attachments` | 公开上传附件 |
| `POST` | `/public/forms/{token}/submissions` | 公开提交表单 |

## 表单管理

### 创建表单

`POST /forms`

请求体：

```json
{
  "title": "活动报名",
  "description": "请如实填写",
  "fields": [
    {"id": "name", "label": "姓名", "type": "text", "required": true}
  ]
}
```

`fields` 可省略，默认空数组。创建后表单为 `draft`，`link`、`publishedAt` 与 `closedAt` 为 `null`，并自动生成对应表格。

响应 `201`：表单对象。

### 列出表单

`GET /forms`

响应 `200`：`{"forms": [Form, …]}`，按 `updatedAt` 倒序。

### 读取表单

`GET /forms/{formId}`

响应 `200`：表单对象。表单不存在回 `404 not_found`。

### 修改表单

`PATCH /forms/{formId}`

请求体至少提供 `title`、`description`、`fields` 之一；`fields` 为完整替换，数组顺序即表格列顺序：

```json
{
  "title": "活动报名（秋季）",
  "fields": [
    {"id": "name", "label": "姓名", "type": "text", "required": true},
    {"id": "role", "label": "身份", "type": "select", "required": true, "options": ["学生", "教师"]}
  ]
}
```

已有字段保留标识即可保留历史记录中的值；新增字段在旧记录中为空；删除字段后旧值仍保留在记录对象中，但表格与导出不再显示；修改字段类型不迁移历史值。`status` 与 `link` 不受本接口影响。

响应 `200`：修改后的表单对象。无有效更新字段回 `400 invalid_request`。

### 发布表单

`POST /forms/{formId}/publish`

请求体可空。首次发布生成填写链接；已发布再次发布是幂等操作；已关闭重新发布沿用原链接并清空 `closedAt`。表单没有字段回 `400 invalid_request`。

响应 `200`：表单对象，`status` 为 `published`。

### 关闭表单

`POST /forms/{formId}/close`

请求体可空。草稿表单回 `409 conflict`；已发布表单变为 `closed` 并记录 `closedAt`；已关闭表单幂等返回。

响应 `200`：表单对象。

## 表格与记录

### 读取表格元信息

`GET /forms/{formId}/table`

响应 `200`：表格对象。

### 列出记录

`GET /forms/{formId}/table/records?limit=50&cursor=…`

查询参数：

- `limit`：每页数量，1–200，默认 `50`。
- `cursor`：上一页返回的 `nextCursor`，不透明字符串。

响应 `200`：

```json
{
  "records": [Record, …],
  "recordCount": 1,
  "nextCursor": "…"
}
```

记录按 `submittedAt` 倒序，时间相同按 `id` 倒序；没有下一页时省略 `nextCursor`。`limit` 或 `cursor` 不合法回 `400 invalid_request`。

### 读取记录

`GET /forms/{formId}/table/records/{recordId}`

响应 `200`：记录对象。表单或记录不存在回 `404 not_found`。

### 删除记录

`DELETE /forms/{formId}/table/records/{recordId}`

响应 `204`，无正文。删除是幂等的：记录不存在也回 `204`；表单不存在回 `404 not_found`。删除记录时同时删除该记录引用的附件，并更新表格记录数量与索引。

### 导出记录

`GET /forms/{formId}/table/export?format=csv`

`format` 取 `csv`（默认）或 `jsonl`，其他值回 `400 invalid_request`。导出按 `submittedAt` 正序，时间相同按 `id` 正序。

`csv` 返回 `text/csv; charset=utf-8`（UTF-8 带 BOM）。表头前两列为 `recordId` 与 `submittedAt`，其后按当前字段顺序使用字段 `label`。多选值用 `;` 连接，附件输出原始文件名，未填写字段为空，字段值按 CSV 规则转义。

`jsonl` 返回 `application/x-ndjson`，每行一个记录对象。

响应头带 `Content-Disposition: attachment; filename="<formId>.<format>"`；没有记录时，CSV 只输出表头，JSONL 输出空正文。

### 读取附件

`GET /forms/{formId}/attachments/{attachmentId}`

响应 `200`，正文为附件原始字节，`Content-Type` 为上传时的类型（未提供时按 `application/octet-stream`），`Content-Disposition` 携带原始文件名。附件不存在或不属于该表单回 `404 not_found`。

## 公开填写

### 读取公开表单

`GET /public/forms/{token}`

不校验服务 JWT。令牌对应已发布或已关闭的表单。

响应 `200`：

```json
{
  "status": "published",
  "title": "活动报名",
  "description": "请如实填写",
  "fields": [
    {"id": "name", "label": "姓名", "type": "text", "required": true}
  ]
}
```

已关闭表单返回 `200` 且 `status` 为 `closed`，页面据此停止提交。令牌不存在回 `404 not_found`。

### 上传附件

`POST /public/forms/{token}/attachments`

不校验服务 JWT；仅 `published` 表单可上传。请求为 `multipart/form-data`，包含文本字段 `fieldId` 与文件字段 `file`。`fieldId` 必须是当前表单的 `file` 类型字段。

响应 `201`：

```json
{
  "attachmentId": "att-...",
  "fieldId": "proof",
  "name": "报名表.pdf",
  "size": 12345,
  "contentType": "application/pdf"
}
```

附件上传后尚未绑定记录；被首次提交引用后绑定到该记录。文件为空回 `400 invalid_request`，超过 16 MiB 回 `413 payload_too_large`，已关闭表单回 `409 conflict`，令牌不存在回 `404 not_found`。

### 提交表单

`POST /public/forms/{token}/submissions`

不校验服务 JWT；仅 `published` 表单可提交。请求体：

```json
{
  "data": {
    "name": "张三",
    "role": "学生",
    "proof": {"attachmentId": "att-..."}
  }
}
```

响应 `201`：

```json
{
  "recordId": "rec-...",
  "submittedAt": "2026-12-29T10:10:00Z"
}
```

响应中的 `recordId` 即记录对象的 `id`。提交按当前表单字段校验：

- 必填字段缺失、类型不符、选项不合法、日期格式不符回 `400 invalid_request`，`message` 指出对应字段。
- `data` 中出现当前表单不存在的字段标识回 `409 conflict`，提示表单字段已变化，需要刷新后重新填写。
- `file` 字段值必须为 `{"attachmentId":"…"}`；附件不存在或不属于本表单或该字段回 `400 invalid_request`；附件已被其他记录绑定回 `409 conflict`。
- 已关闭表单回 `409 conflict`。
- 每次成功提交生成一条新记录，MVP 不做重复提交检测；请求进行中由客户端避免重复点击。

记录写入时，附件引用以外的元信息以服务端解析结果为准；未填写的可选字段不写入 `data`。
