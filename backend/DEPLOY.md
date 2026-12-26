# 部署 AI 换装服务

## 配置和启动

在 `backend` 目录复制 `.env.example` 为 `.env`，按[快速开始](../README.md)生成 `TRYON_API_KEYS`（支持逗号分隔多个令牌，单个长度 32–512）。没有令牌时服务仍能启动，默认拒绝受保护的请求。云端密钥只填入本地环境，不要提交这些文件。

- 原生运行：在 `backend` 执行 `go run .`。默认监听 `:8000`，仅本机使用时建议在 `.env` 设置 `NVZHUANG_SERVER_ADDRESS=127.0.0.1:8000`。
- Docker：在仓库根目录执行 `docker compose up -d --build`（Compose 2.24+）。镜像内置空白模板，Compose 读取可选的 `backend/.env`，仅发布到回环端口 8000。容器内的回环地址指向容器自身，使用宿主机 ComfyUI 时请原生运行后端。
- 验证：访问 `http://127.0.0.1:8000/readyz`，应返回 `status: ready`。令牌变更后重启进程或重新创建容器。

未创建 `manifest/config/config.yaml` 时自动读取 [config.example.yaml](manifest/config/config.example.yaml)。系统环境变量优先于 `.env`，再回退到配置文件。使用 `NVZHUANG_` 覆盖已存在的配置项，例如 `NVZHUANG_LLM_MODELS_GPT_IMAGE_BASE_URL`。云端服务必须使用 HTTPS。默认每个调用方每分钟 10 次、每日 100 次，云端生成另设每人每日 20 次及全局每日 100 次预算，限额在进程内维护，重启会重置。

## 同源 HTTPS 部署

只发布 `index.html`、三个 `data*.js` 和 `assets/`。将网页与 `/api/` 部署在同一 HTTPS 站点。通过 `NVZHUANG_SECURITY_TRUSTED_ORIGINS=https://example.org` 配置站点的实际 Origin，不能使用通配符。以下片段放入已配置 TLS 的 Nginx 站点，保留原始 Host 并去掉 `/api/` 前缀：

```nginx
location /api/ {
    client_max_body_size 24m;
    proxy_set_header Host $http_host;
    proxy_pass http://127.0.0.1:8000/;
    proxy_read_timeout 960s;
    proxy_request_buffering off;
    proxy_buffering off;
    access_log off;
}
```

网页后端地址只接受同源 HTTPS 或本机回环。设置中心优先于页面预设和 `?tryon=`，线上默认使用 `/api`。不要在 URL、代理日志或错误追踪中记录凭据、请求体或响应图片。不要将 `/metrics` 经反代公开，可设置 `NVZHUANG_OBSERVABILITY_METRICS_ENABLED=false` 关闭指标。
