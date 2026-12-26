# 衣装集 · AI 换装增强版 v2.0

从 1,407 套写实服装和 1,320 套动漫服装里选款，搭配 1,499 张 AI 模特参考图，或上传自己的人像与服装。浏览、双语搜索和选图无需账号或模型密钥。

## 本地运行

使用 Node.js 20 或以上版本，在仓库根目录执行：

```sh
node scripts/serve.mjs
```

打开 [本机图库](http://127.0.0.1:5173/)。点击服装卡片上的试穿按钮，选择模特或上传人像。也可上传一张全套服装图，或依次上传上装和下装。可选自然站立、挥手、比心、剪刀手、坐姿、侧身回望六种姿势。

网页只读取图库静态文件。请勿直接把含有 `.env` 和 `.git` 的仓库根目录作为网站目录。

## 启用 AI 换装

1. 将 [backend/.env.example](backend/.env.example) 复制为 `backend/.env`。运行 `node -e "console.log(require('node:crypto').randomBytes(32).toString('hex'))"` 在本机生成随机令牌，填入 `TRYON_API_KEYS`。
2. 任选一种模型：在该文件中设置 `GEMINI_API_KEY`、`OPENAI_API_KEY` 或 `ARK_API_KEY`；也可以在后端所在机器启动 ComfyUI，无需云端密钥。
3. 在另一个终端进入 `backend`，执行 `go run .`（Go 1.23+）。使用云端模型时，也可在仓库根目录执行 `docker compose up -d --build` 启动后端。
4. 进入网页的「管理配置」，填写同一个后端访问令牌。本地默认连接 `http://127.0.0.1:8000`。如果使用个人模型配置，先选协议，再填自己的模型密钥和模型名。每次云端生成前需确认可能产生的费用。

配置保存在当前浏览器的 localStorage，生成结果保存在 IndexedDB。清除站点数据会删除这些记录。个人密钥只随本次请求交给换装后端，再由后端调用相应模型。云端模式会向所选服务商发送图片；ComfyUI 模式由本机工作流处理图片。共用设备使用后请清除本地配置和记录。

[部署与安全配置](backend/DEPLOY.md) · [API 与本地工作流](backend/README.MD)

## 图库和分享链接

| 数据 | 内容 | 本地资源 |
| --- | --- | --- |
| `data.js` | 写实服装 | `assets/thumbs`、`assets/img` |
| `data-anime.js` | [动漫服装](https://ai-costume-anime-gallery.pages.dev/) | `assets/anime` |
| `data-portrait.js` | [AI 模特脸部与造型](https://ai-portrait-gallery.pages.dev/) | `assets/portrait` |

`?lang=en&q=white` 切换为英文并搜索，`?db=anime` 和 `?db=portrait` 切换图库，`#fitting` 直接打开试穿台。原尺寸图片缺失时可下载本地 WebP。生成图按真实格式下载。

## 验证

```sh
node --test tests/frontend_tryon_test.mjs tests/portrait_integration_test.mjs
cd backend
go test ./...
go vet ./...
```

## 📄 使用许可

- 可免费用于作品创作（含商业使用、编辑、参考使用）
- 图像数据本身（原尺寸或加工后）禁止再分发、转载、再销售
- 所有图像均为 AI 生成（t2i），非真实商品照片

## 📝 数据说明

数据存于 `data.js`，每条记录包含：

| 字段 | 说明 |
|---|---|
| `id` | 编号（如 `SPR-0001`） |
| `カテゴリ` | 分类（日文分类名，如「春」） |
| `キーワード` | 关键词（英文，空格分隔） |
| `サムネ` | 缩略图路径 |
| `画像` | 展示图路径 |
| `原寸` | 原尺寸 PNG 路径 |

> 说明：`カテゴリ`、`キーワード`、`サムネ`、`画像`、`原寸` 是数据原始的日文字段名，为保持与原站数据兼容而保留。网站会在前端自动将它们本地化为中文或英文展示。

### Data Fields (English)

Each record in `data.js` contains the following fields:

| Field | Description |
|---|---|
| `id` | Identifier (e.g. `SPR-0001`) |
| `カテゴリ` | Category (Japanese category name, e.g. "春" for Spring) |
| `キーワード` | Keywords (English, space-separated) |
| `サムネ` | Thumbnail image path |
| `画像` | Display image path |
| `原寸` | Full-size PNG path |

> Note: `カテゴリ`, `キーワード`, `サムネ`, `画像`, and `原寸` are the original Japanese field names kept for compatibility with the source data. The site localizes them to Chinese or English on the frontend automatically.
