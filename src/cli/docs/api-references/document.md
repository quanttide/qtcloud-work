# document

```bash
qtcloud-work document list [--json] [--out <文件>]
qtcloud-work document list <名字> [--show]
```

一个动作两种形态：不给名字按资产类别列工作区里的全部条目；给名字按名找文档。

## document list（不给名字）

按资产类别列出工作区里的全部条目。`--out` 落一份目录快照：

```json
{
  "root": "quanttide-work",
  "count": 79,
  "entries": [{ "category": "档案", "path": "data/profile", "names": ["profile", "档案"] }]
}
```

每条含类别、路径与全部名字。名字收资产的中英名、目录名、README 里的中文名、文档文件名与篇内一级标题。

## document list &lt;名字&gt;

按名找文档，认文件名与篇内一级标题。先精确匹配，不中再模糊兜底。`--show` 连正文一起打印；不给名字时不能带 `--show`。命中目录则列目录下的条目。找不到返回失败。
