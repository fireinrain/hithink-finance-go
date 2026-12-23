# SDK 设计说明

## 设计目标

1. **薄封装、不复制服务端业务逻辑**：每个公开 GET 路由对应单独方法；请求参数原样作为 query 传递，不在 SDK 里重写股票代码、报告期或分页规则。
2. **响应前向兼容**：统一信封字段强类型化，`data` 保留为 `json.RawMessage`。上游新增字段不会因为结构体缺字段而丢失。
3. **可控失败**：每次请求都受 `context.Context` 控制，有限重试、超时、并发数和响应体上限均可配置。
4. **可扩展**：接口路径集中在 `endpoints.go`，方法集中在 `services.go`，底层请求与错误处理在 `client.go`、`retry.go`。新增接口只需增加 Endpoint 常量、目录记录和 Service 方法。
5. **最小依赖**：只使用 Go 标准库，不依赖 CGO、数据库驱动或第三方 HTTP 框架。

## 分层

```text
Business services (Meta / AShare / Index / Fund / Futures / Options / ...)
        |
        v
Client.Get(ctx, Endpoint, Params)
        |
        +-- concurrency gate
        +-- URL/query assembly
        +-- X-api-key + common headers
        +-- HTTP transport / context / timeout
        +-- bounded retry + Retry-After + jitter
        +-- HTTP status + JSON business-code validation
        v
APIResponse { code, message, request_id, data: json.RawMessage }
```

## 并发与重试

- `Client` 和各 Service 可并发使用；`http.Client` 可复用连接。
- `MaxConcurrent` 为整个逻辑请求设置并发门闩，重试期间仍占用一个并发槽，避免限流后大量请求同时重放。
- 默认最多 3 次尝试，默认退避基数 250ms、上限 3s、抖动 ±20%。
- 会重试网络传输失败、HTTP 5xx、业务码 5000–5999，以及明确标记为 `rate_limited` 的秒级限流。
- `daily_limited`、参数错误、认证错误、权限错误不会被自动重试。
- 解析失败、响应体过大和证书校验失败不会自动重试。

## 数据语义

SDK 不把 `null` 转成 `0`、空字符串或空数组，也不自行填充缺失字段。所有时间戳、时区、百分数单位、复权口径、报告期口径等由官方端点文档定义，调用方必须遵守对应接口的参数和字段说明。

## 大文件下载

Market Dumps 的签名接口先返回短时效预签名 URL。`DecodeDownloadInfo` 用于提取 URL；`DownloadParquet` 通过调用方传入的 `io.Writer` 流式下载，而且不向对象存储主机发送 API Key。签名 URL 不应记录在日志或持久化存储中。下载默认不受 JSON API 的 15 秒总超时限制，建议通过 context deadline 或 `Options.DownloadTimeout` 设置适当边界。

## 新增公开接口

1. 在 `endpoints.go` 添加 `Endpoint...` 常量。
2. 在 `endpointCatalog` 添加唯一的 Path、Group、Method、Doc 记录。
3. 在 `services.go` 添加薄方法，转调 `s.client.Get`。
4. 更新 `docs/API_REFERENCE.md`，补充端点参数文档链接。
5. 增加 httptest 覆盖路径、query、认证和错误语义。

请勿把官方明确标记为“端内专用”的能力加进公开服务列表。
