# AI 换装 API

按[部署指南](DEPLOY.md)启动后端。除健康检查外，业务请求需携带 `Authorization: Bearer <后端访问令牌>`。令牌和云端模型密钥是不同的凭据。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/tryon` | JSON 换装请求，返回 `data.image`（Base64）、`data.mime` 和 `data.model` |
| GET | `/comfyui/health` | 检查本地 API、工作流节点和模型可用性 |
| GET | `/providers/health` | 检查模型配置与连通性，不生成图片 |
| GET | `/healthz`、`/readyz` | 进程存活及就绪状态，不代表配置了密钥 |
| GET | `/metrics` | 默认仅回环可访问的聚合统计 |

请求示例（将占位符替换成图片的 Base64 内容）：

```json
{
  "person_image": "<人像>",
  "garment_image": "<服装>",
  "model": "comfyui",
  "size": "1024x1536",
  "lang": "zh"
}
```

云端模型别名为 `gemini`、`gpt-image`、`doubao`，须在用户确认费用后传入 `cost_acknowledged: true`。`pose_id` 为可选字段，只允许 `natural`、`wave`、`heart`、`peace`、`sitting`、`profile`。个人模型请求的 `client_config` 仅允许三种协议各自的官方 HTTPS 根地址。字段见 [Go 请求定义](api/tryon/v1/tryon.go)。

图片支持 JPEG、PNG、WebP，单张解码后最多 8 MiB，宽高各 256 至 8192 像素，最多 2000 万像素。请求体最多 24 MiB。401 表示令牌缺失或无效，402 表示未确认费用，403 表示来源不允许，413/422 表示请求体或图片不合规，429 表示达到调用限制。

## 本机 ComfyUI

在后端所在机器运行 ComfyUI（回环端口 8188）。根据 [Qwen 工作流](workflows/comfyui_qwen_image_edit_2511_api.json) 或 [H3 工作流](workflows/comfyui_h3_ref2va_still_api.json) 安装对应的节点和模型权重，权重不随仓库分发。使用 `comfyui` 时优先检测 Qwen，未就绪时检查 H3；也可指定 `comfyui-qwen` 或 `comfyui-h3`。地址、工作流路径和节点映射只读取服务端配置。ComfyUI 自身会使用输入输出目录，请在本机管理其文件保留策略。
