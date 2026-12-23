# hithink-finance-go

同花顺 Financial-API 的 Go SDK 封装，覆盖仓库接口目录中 **116 个公开 REST GET 端点**，使用 Go 标准库，无第三方依赖。

> 项目依据：<https://github.com/Hithink-Tech-Org/Financial-API>  
> REST 契约：<https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/README.md>

## 能力

- `X-api-key` 认证，默认 Base URL：`https://fuyao.aicubes.cn`。
- 同时验证 HTTP 状态码和 JSON 信封 `code`；业务错误转换为 `*APIError`。
- 默认 15 秒 HTTP 超时、连接池、有限次数指数退避和随机抖动。
- 只对可重试的网络错误、服务端错误，以及明确的秒级 `rate_limited` 限流进行有限重试。
- 对 `daily_limited` 不重试；参数错误、认证错误、权限错误不盲目重试。
- `data` 使用 `json.RawMessage`，保留 `null`、字段顺序之外的结构和值，不因上游字段变化而丢数据。
- 可配置并发上限、HTTP Client、响应大小、重试策略和回调。
- 包含全市场 Parquet 下载签名 URL 接口与安全下载方法；签名 URL 不会被当作 API Key 头转发。
- 公开路由清单可通过 `Endpoints()` 查询。

## 安装

```bash
go get github.com/your-org/hithink-finance-go
```

本仓库生成包的 `go.mod` 使用了占位模块路径 `github.com/your-org/hithink-finance-go`。发布或放入自己的 Git 仓库前，请将 `go.mod` 与示例 import 改成你的真实模块路径。

## 凭据

在 <https://fuyao.aicubes.cn/admin/> 获取 API Key，然后通过环境变量配置，不要写入源码或提交到 Git：

```bash
export HITHINK_FINANCE_API_KEY='你的 API Key'
```

## 快速使用

```go
package main

import (
    "context"
    "fmt"
    "net/url"

    finance "github.com/your-org/hithink-finance-go"
)

func main() {
    client, err := finance.NewFromEnv()
    if err != nil { panic(err) }

    resp, err := client.AShare.PricesSnapshot(context.Background(), url.Values{
        "thscodes": {"600519.SH,000001.SZ"},
    })
    if err != nil { panic(err) }

    var data map[string]any
    if err := resp.Decode(&data); err != nil { panic(err) }
    fmt.Printf("request_id=%s data=%v\n", resp.RequestID, data)
}
```

## 服务分组

```go
client.Meta       // 标的目录、搜索
client.AShare     // A 股行情、财报、竞价、涨跌停、龙虎榜、热榜等
client.Index      // 指数目录、成分股、行情
client.HKShare    // 港股 IPO
client.Fund       // 公募基金资料、行情、财务、净值、持仓、经理、回测等
client.Futures    // 期货品种、合约、行情、持仓、基差、仓单
client.Options    // 期权品种、合约、行情
client.News       // 资讯、快讯、公告
client.Dumps      // 全市场 Parquet 下载签名 URL
```

所有方法签名均为：

```go
func (s *XService) Method(ctx context.Context, params hithinkfinance.Params) (*hithinkfinance.APIResponse, error)
```

参数完全按照官方端点页传入。示例：

```go
params := url.Values{
    "thscodes": {"600519.SH"},
    "stage": {"final"},
}
resp, err := client.AShare.AuctionSnapshot(ctx, params)
```

## 稳定性策略

默认最多 3 次尝试（包括首次请求），延迟指数退避，带 ±20% 默认随机抖动（可通过 `DisableJitter` 关闭）。重试的主要范围是网络传输错误、HTTP 5xx、业务码 5000–5999、以及 `code=4001` 且 `message=rate_limited` 的秒限额。日限额 `daily_limited` 不会自动重试。可根据服务端额度配置 `MaxConcurrent` 和 `Retry`。

```go
client, err := finance.NewClient(finance.Options{
    APIKey: os.Getenv(finance.APIKeyEnv),
    Timeout: 20 * time.Second,
    DownloadTimeout: 0, // 大文件下载由 context 控制，不受普通 API 15s 超时限制
    MaxConcurrent: 4,
    Retry: finance.RetryPolicy{
        MaxAttempts: 3,
        BaseDelay: 300 * time.Millisecond,
        MaxDelay: 3 * time.Second,
        JitterFraction: 0.2,
    },
    OnRetry: func(e finance.RetryEvent) {
        // 请勿输出 API Key、完整 URL 或签名下载 URL。
        log.Printf("retry path=%s attempt=%d status=%d code=%d", e.Path, e.Attempt, e.HTTPStatus, e.Code)
    },
})
```

## 错误处理

```go
resp, err := client.AShare.PricesSnapshot(ctx, params)
if err != nil {
    var apiErr *finance.APIError
    if errors.As(err, &apiErr) {
        switch {
        case apiErr.IsDailyLimited():
            // 今日额度已用完：停止请求，不要重试。
        case apiErr.IsRateLimited():
            // SDK 已做有限退避；仍失败时降低调用频率/并发。
        default:
            // 根据 Code / HTTPStatus / RequestID 诊断。
        }
    }
    return err
}
_ = resp
```

业务成功条件是 HTTP 200 且 `code == 0`。`data: null` 不会被 SDK 自动补零；历史行情/财报的空组、时间戳和分页数据应由调用方按端点契约处理。

## 全市场 Parquet

```go
signed, err := client.Dumps.DailyKDownloadURL(ctx)
if err != nil { return err }
info, err := finance.DecodeDownloadInfo(signed)
if err != nil { return err }
file, err := os.Create("daily-k.parquet")
if err != nil { return err }
defer file.Close()
_, err = client.DownloadParquet(ctx, info.PresignedURL, file)
```

预签名 URL 有效期约 5 分钟，是短期凭据。不要打印、记录或持久化；获取后立即下载。客户端下载功能仅流式写入调用方提供的 `io.Writer`，不会自动创建文件。

## 扩展自定义公开端点

如果官方文档新增端点而 SDK 尚未更新，可以用底层 `Client.Get`：

```go
resp, err := client.Get(ctx, finance.Endpoint("/api/new/public/path"), params)
```

路径必须位于 `/api/` 下。新端点需要明确遵循公开 API 权限与 GET 契约。

## 验证

```bash
go test ./...
go vet ./...
```

SDK 使用 `httptest` 覆盖认证头、路由参数、成功解码、日限额不重试、秒限额退避以及端点目录唯一性。未配置真实 API Key 时不调用真实服务；因此联网权限、Key 额度和实际数据仍需由你自己的凭据验证。

## License

本 SDK 代码采用 MIT License。上游接口文档及服务数据的授权仍以同花顺官方协议为准。
