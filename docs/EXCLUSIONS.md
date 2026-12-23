# 未封装的端内专用能力

上游文档明确将下列能力标记为“端内专用”。上游说明：这些接口不作为公开 REST API、MCP、CLI 或 Python SDK 的接入入口，API Key 不赋予这些能力的调用权限。因此本 Go SDK 不生成调用方法，也不尝试绕过授权。

| 功能 | 文档路由 | 不封装原因 |
|---|---|---|
| 同花顺新增概念 | `/api/a-share-index/baseinfo/new-concepts` | 端内专用 |
| 指数主力资金流向 | `/api/a-share-index/capital-flow/intraday` | 端内专用 |
| 市场成交额预测 | `/api/a-share/special-data/turnover-prediction-snapshot` | 端内专用 |
| 筹码形态可选日期 | `/api/a-share/special-data/chip-shape-dates` | 端内专用 |
| 筹码形态股票筛选 | `/api/a-share/special-data/chip-shape-stocks` | 端内专用 |
| A 股资金流向快照 | `/api/a-share/capital-flow/snapshot` | 端内专用 |
| A 股资金流向历史 | `/api/a-share/capital-flow/historical` | 端内专用 |
| A 股主力资金分钟序列 | `/api/a-share/capital-flow/intraday` | 端内专用 |
| 高频历史 | `/api/a-share/high-frequency/historical` | 端内专用 |
| 单日高频分时 | `/api/a-share/high-frequency/intraday` | 端内专用 |
| 宽基 ETF 申购净流入 | `/api/fund/etf-flow/net-inflow-historical` | 端内专用 |
| 期货 F10 宏观指标历史 | `/api/futures/fundamentals/indicators-historical` | 端内专用 |
| 资讯事件库 | `/api/news/events/search` | 端内专用 |

以上排除项不计入 116 个公开路由。若上游未来将某项明确变更为公开 REST 接口，再按正式参数和权限文档加入目录。
