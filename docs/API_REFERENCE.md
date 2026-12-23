# API 目录（公开 REST）

本 SDK 当前提供 **116 个公开 GET 路由** 的独立方法封装。接口参数及返回字段以官方接口页为准；本 SDK 将 query 参数原样传递，并把响应 `data` 保留为 `json.RawMessage`。

官方文档入口：<https://github.com/Hithink-Tech-Org/Financial-API/tree/main/docs/api>

## Meta

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.Meta.TickersList` | `GET /api/meta/tickers/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/meta/tickers-list.md) |
| `Client.Meta.TickersSearch` | `GET /api/meta/tickers/search` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/meta/tickers-search.md) |

## AShare

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.AShare.CalendarTradingDays` | `GET /api/a-share/calendar/trading-days` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/calendar-trading-days.md) |
| `Client.AShare.IPOCalendarList` | `GET /api/a-share/ipo/calendar-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/ipo-calendar-list.md) |
| `Client.AShare.PricesSnapshot` | `GET /api/a-share/prices/snapshot` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/prices.md#prices-snapshot) |
| `Client.AShare.PricesHistorical` | `GET /api/a-share/prices/historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/prices.md#prices-historical) |
| `Client.AShare.PricesHistoricalBatch` | `GET /api/a-share/prices/historical-batch` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/prices.md#prices-historical-batch) |
| `Client.AShare.FinancialsIndicators` | `GET /api/a-share/financials/indicators` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials-indicators.md) |
| `Client.AShare.FinancialsIncomeStatements` | `GET /api/a-share/financials/income-statements` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials.md#financials-income-statements) |
| `Client.AShare.FinancialsBalanceSheets` | `GET /api/a-share/financials/balance-sheets` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials.md#financials-balance-sheets) |
| `Client.AShare.FinancialsCashFlowStatements` | `GET /api/a-share/financials/cash-flow-statements` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials.md#financials-cash-flow-statements) |
| `Client.AShare.FinancialsIncomeStatementsBatch` | `GET /api/a-share/financials/income-statements-batch` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials.md#financials-income-statements-batch) |
| `Client.AShare.FinancialsBalanceSheetsBatch` | `GET /api/a-share/financials/balance-sheets-batch` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials.md#financials-balance-sheets-batch) |
| `Client.AShare.FinancialsCashFlowStatementsBatch` | `GET /api/a-share/financials/cash-flow-statements-batch` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/financials.md#financials-cash-flow-statements-batch) |
| `Client.AShare.SpecialDataDragonTigerList` | `GET /api/a-share/special-data/dragon-tiger-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/special-data-dragon-tiger-list.md) |
| `Client.AShare.SpecialDataLimitUpStatistics` | `GET /api/a-share/special-data/limit-up-statistics` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/special-data-limit-up-statistics.md) |
| `Client.AShare.SpecialDataDragonTigerStockInstitution` | `GET /api/a-share/special-data/dragon-tiger-stock-institution` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/special-data-dragon-tiger-stock-institution.md) |
| `Client.AShare.SpecialDataAbnormalMonitorList` | `GET /api/a-share/special-data/abnormal-monitor-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/special-data-abnormal-monitor-list.md) |
| `Client.AShare.SpecialDataAnomalyAnalysisList` | `GET /api/a-share/special-data/anomaly-analysis-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/anomaly-analysis.md#special-data-anomaly-analysis-list) |
| `Client.AShare.SpecialDataAnomalyAnalysisStock` | `GET /api/a-share/special-data/anomaly-analysis-stock` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/anomaly-analysis.md#special-data-anomaly-analysis-stock) |
| `Client.AShare.AuctionSnapshot` | `GET /api/a-share/auction/snapshot` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/auction.md#auction-snapshot) |
| `Client.AShare.AuctionShortTermBenchmark` | `GET /api/a-share/auction/short-term-benchmark` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/auction.md#auction-short-term-benchmark) |
| `Client.AShare.SpecialDataSkyrocketList` | `GET /api/a-share/special-data/skyrocket-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/hot-list-data.md#special-data-skyrocket-list) |
| `Client.AShare.SpecialDataHotStockList` | `GET /api/a-share/special-data/hot-stock-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/hot-list-data.md#special-data-hot-stock-list) |
| `Client.AShare.SpecialDataHotStockListHistory` | `GET /api/a-share/special-data/hot-stock-list-history` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/hot-list-data.md#special-data-hot-stock-list-history) |
| `Client.AShare.SpecialDataHotStockRankTrend` | `GET /api/a-share/special-data/hot-stock-rank-trend` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/hot-list-data.md#special-data-hot-stock-rank-trend) |
| `Client.AShare.SpecialDataLimitUpPool` | `GET /api/a-share/special-data/limit-up-pool` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/limit-up-data.md#special-data-limit-up-pool) |
| `Client.AShare.SpecialDataLimitDownPool` | `GET /api/a-share/special-data/limit-down-pool` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/limit-up-data.md#special-data-limit-down-pool) |
| `Client.AShare.SpecialDataLimitBreakPool` | `GET /api/a-share/special-data/limit-break-pool` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/limit-up-data.md#special-data-limit-break-pool) |
| `Client.AShare.SpecialDataLimitUpLadder` | `GET /api/a-share/special-data/limit-up-ladder` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/limit-up-data.md#special-data-limit-up-ladder) |
| `Client.AShare.SpecialDataDragonTigerDepartmentClassicRecord` | `GET /api/a-share/special-data/dragon-tiger-department-classic-record` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/dragon-tiger-department.md#special-data-dragon-tiger-department-classic-record) |
| `Client.AShare.SpecialDataDragonTigerDepartmentHistory` | `GET /api/a-share/special-data/dragon-tiger-department-history` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/dragon-tiger-department.md#special-data-dragon-tiger-department-history) |
| `Client.AShare.SpecialDataAuctionStockOpportunities` | `GET /api/a-share/special-data/auction-stock-opportunities` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/auction-opportunities.md#special-data-auction-stock-opportunities) |
| `Client.AShare.SpecialDataAuctionOpportunityDates` | `GET /api/a-share/special-data/auction-opportunity-dates` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/auction-opportunities.md#special-data-auction-opportunity-dates) |
| `Client.AShare.ValuationsSnapshot` | `GET /api/a-share/valuations/snapshot` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/valuations-snapshot.md) |
| `Client.AShare.CorporateActionsAdjustmentFactors` | `GET /api/a-share/corporate-actions/adjustment-factors` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/a-share/corporate-actions-adjustment-factors.md) |

## Index

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.Index.CatalogThsIndexList` | `GET /api/a-share-index/catalog/ths-index-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/index/a-share-index.md#catalog-ths-index-list) |
| `Client.Index.ConstituentsThsStockList` | `GET /api/a-share-index/constituents/ths-stock-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/index/a-share-index.md#constituents-ths-stock-list) |
| `Client.Index.PricesSnapshot` | `GET /api/a-share-index/prices/snapshot` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/index/a-share-index.md#prices-snapshot) |
| `Client.Index.PricesHistorical` | `GET /api/a-share-index/prices/historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/index/a-share-index.md#prices-historical) |
| `Client.Index.PricesHistoricalBatch` | `GET /api/a-share-index/prices/historical-batch` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/index/a-share-index.md#prices-historical-batch) |

## HKShare

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.HKShare.IPOApplicationList` | `GET /api/hk-share/ipo/application-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/hk-share/hk-share-ipo.md#ipo-application-list) |
| `Client.HKShare.IPOCalendarList` | `GET /api/hk-share/ipo/calendar-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/hk-share/hk-share-ipo.md#ipo-calendar-list) |
| `Client.HKShare.IPOIssueDetail` | `GET /api/hk-share/ipo/issue-detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/hk-share/hk-share-ipo.md#ipo-issue-detail) |

## Fund

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.Fund.CompaniesDetail` | `GET /api/fund/companies/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/companies-detail.md) |
| `Client.Fund.ProfileDetail` | `GET /api/fund/profile/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/profile-detail.md) |
| `Client.Fund.MarketSnapshot` | `GET /api/fund/market/snapshot` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-market.md#market-snapshot) |
| `Client.Fund.MarketHistorical` | `GET /api/fund/market/historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-market.md#market-historical) |
| `Client.Fund.MarketHistoricalBatch` | `GET /api/fund/market/historical-batch` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-market.md#market-historical-batch) |
| `Client.Fund.FinancialsIndicators` | `GET /api/fund/financials/indicators` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-financials.md#financials-indicators) |
| `Client.Fund.FinancialsIncomeStatements` | `GET /api/fund/financials/income-statements` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-financials.md#financials-income-statements) |
| `Client.Fund.FinancialsBalanceSheets` | `GET /api/fund/financials/balance-sheets` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-financials.md#financials-balance-sheets) |
| `Client.Fund.PerformanceNAV` | `GET /api/fund/performance/nav` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-performance.md#performance-nav) |
| `Client.Fund.PerformanceNAVSnapshot` | `GET /api/fund/performance/nav-snapshot` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-performance.md#performance-nav-snapshot) |
| `Client.Fund.PerformanceNAVVolatility` | `GET /api/fund/performance/nav-volatility` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-performance.md#performance-nav-volatility) |
| `Client.Fund.PerformanceReturns` | `GET /api/fund/performance/returns` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-performance.md#performance-returns) |
| `Client.Fund.PerformanceIndicatorsHistorical` | `GET /api/fund/performance/indicators-historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-performance.md#performance-indicators-historical) |
| `Client.Fund.PerformanceDrawdowns` | `GET /api/fund/performance/drawdowns` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-performance.md#performance-drawdowns) |
| `Client.Fund.PortfolioHoldings` | `GET /api/fund/portfolio/holdings` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/portfolio-holdings.md) |
| `Client.Fund.PortfolioStockHistory` | `GET /api/fund/portfolio/stock-history` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-portfolio.md#portfolio-stock-history) |
| `Client.Fund.PortfolioBondHistory` | `GET /api/fund/portfolio/bond-history` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-portfolio.md#portfolio-bond-history) |
| `Client.Fund.PortfolioStockReportDates` | `GET /api/fund/portfolio/stock-report-dates` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-portfolio.md#portfolio-stock-report-dates) |
| `Client.Fund.PortfolioBondReportDates` | `GET /api/fund/portfolio/bond-report-dates` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-portfolio.md#portfolio-bond-report-dates) |
| `Client.Fund.PortfolioAssetAllocation` | `GET /api/fund/portfolio/asset-allocation` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-portfolio.md#portfolio-asset-allocation) |
| `Client.Fund.PortfolioIndustryAllocation` | `GET /api/fund/portfolio/industry-allocation` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-portfolio.md#portfolio-industry-allocation) |
| `Client.Fund.HoldersDetail` | `GET /api/fund/holders/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-holders.md#holders-detail) |
| `Client.Fund.HoldersTop` | `GET /api/fund/holders/top` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-holders.md#holders-top) |
| `Client.Fund.ManagersInvestmentStyle` | `GET /api/fund/managers/investment-style` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-managers.md#managers-investment-style) |
| `Client.Fund.ManagersPerformance` | `GET /api/fund/managers/performance` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-managers.md#managers-performance) |
| `Client.Fund.ManagersExperience` | `GET /api/fund/managers/experience` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-managers.md#managers-experience) |
| `Client.Fund.ManagersDetail` | `GET /api/fund/managers/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-managers.md#managers-detail) |
| `Client.Fund.BacktestResult` | `GET /api/fund/backtest/result` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-backtest.md#backtest-result) |
| `Client.Fund.BacktestIndicators` | `GET /api/fund/backtest/indicators` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-backtest.md#backtest-indicators) |
| `Client.Fund.QuotaSummary` | `GET /api/fund/quota/summary` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-quota.md#quota-summary) |
| `Client.Fund.QuotaList` | `GET /api/fund/quota/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/fund-quota.md#quota-list) |
| `Client.Fund.NewsArticleList` | `GET /api/fund/news/article-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/news-article-list.md) |
| `Client.Fund.OfferingsList` | `GET /api/fund/offerings/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/offerings-list.md) |
| `Client.Fund.DiagnosticsDetail` | `GET /api/fund/diagnostics/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/diagnostics-detail.md) |
| `Client.Fund.CorporateActionsDividends` | `GET /api/fund/corporate-actions/dividends` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/fund/corporate-actions-dividends.md) |

## Futures

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.Futures.CalendarTradingSchedule` | `GET /api/futures/calendar/trading-schedule` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/calendar-trading-schedule.md) |
| `Client.Futures.CalendarSessionTimeline` | `GET /api/futures/calendar/session-timeline` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/calendar-session-timeline.md) |
| `Client.Futures.VarietiesList` | `GET /api/futures/varieties/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/varieties-list.md) |
| `Client.Futures.VarietyPlatesList` | `GET /api/futures/variety-plates/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/variety-plates-list.md) |
| `Client.Futures.ContractsDetail` | `GET /api/futures/contracts/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-reference.md#contracts-detail) |
| `Client.Futures.ContractsList` | `GET /api/futures/contracts/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-reference.md#contracts-list) |
| `Client.Futures.PricesIntraday` | `GET /api/futures/prices/intraday` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-prices.md#prices-intraday) |
| `Client.Futures.PricesDaily` | `GET /api/futures/prices/daily` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-prices.md#prices-daily) |
| `Client.Futures.PositionsVarietyDaily` | `GET /api/futures/positions/variety-daily` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-positions.md#positions-variety-daily) |
| `Client.Futures.PositionsCompanyVarietyDaily` | `GET /api/futures/positions/company-variety-daily` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-positions.md#positions-company-variety-daily) |
| `Client.Futures.PositionsContractDaily` | `GET /api/futures/positions/contract-daily` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-positions.md#positions-contract-daily) |
| `Client.Futures.PositionsContractHistorical` | `GET /api/futures/positions/contract-historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-positions.md#positions-contract-historical) |
| `Client.Futures.PositionsCompanyList` | `GET /api/futures/positions/company-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-positions.md#positions-company-list) |
| `Client.Futures.BasisMainContinuousLatest` | `GET /api/futures/basis/main-continuous-latest` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-basis.md#basis-main-continuous-latest) |
| `Client.Futures.BasisHistorical` | `GET /api/futures/basis/historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-basis.md#basis-historical) |
| `Client.Futures.WarehouseReceiptsHistorical` | `GET /api/futures/warehouse-receipts/historical` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/warehouse-receipts-historical.md) |
| `Client.Futures.ContractsMainContinuousList` | `GET /api/futures/contracts/main-continuous-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-contracts-extended.md#contracts-main-continuous-list) |
| `Client.Futures.ContractsMainList` | `GET /api/futures/contracts/main-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-contracts-extended.md#contracts-main-list) |
| `Client.Futures.ContractsSecondaryMainList` | `GET /api/futures/contracts/secondary-main-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-contracts-extended.md#contracts-secondary-main-list) |
| `Client.Futures.ContractsCommodityIndexList` | `GET /api/futures/contracts/commodity-index-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/futures/futures-contracts-extended.md#contracts-commodity-index-list) |

## Options

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.Options.CalendarSessionTimeline` | `GET /api/options/calendar/session-timeline` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/options/calendar-session-timeline.md) |
| `Client.Options.VarietiesList` | `GET /api/options/varieties/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/options/varieties-list.md) |
| `Client.Options.ContractsDetail` | `GET /api/options/contracts/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/options/options-reference.md#contracts-detail) |
| `Client.Options.ContractsList` | `GET /api/options/contracts/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/options/options-reference.md#contracts-list) |
| `Client.Options.PricesIntraday` | `GET /api/options/prices/intraday` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/options/options-prices.md#prices-intraday) |
| `Client.Options.PricesDaily` | `GET /api/options/prices/daily` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/options/options-prices.md#prices-daily) |

## News

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.News.ArticleDetail` | `GET /api/news/article/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/article-detail.md) |
| `Client.News.TopicHotList` | `GET /api/news/topic/hot-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/topic-hot-list.md) |
| `Client.News.AnomalyAnalysis` | `GET /api/news/anomaly/analysis` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/anomaly-analysis.md) |
| `Client.News.StockTimelineList` | `GET /api/news/stock/timeline-list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/stock-timeline-list.md) |
| `Client.News.FlashList` | `GET /api/news/flash/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/news-flash.md#flash-list) |
| `Client.News.FlashRefresh` | `GET /api/news/flash/refresh` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/news-flash.md#flash-refresh) |
| `Client.News.NoticeList` | `GET /api/news/notice/list` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/news-notice.md#notice-list) |
| `Client.News.NoticeDetail` | `GET /api/news/notice/detail` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/news/news-notice.md#notice-detail) |

## Dumps

| Go 方法 | HTTP 路径 | 官方参数文档 |
|---|---|---|
| `Client.Dumps.DailyKDownloadURL` | `GET /api/dump/market-dumps/daily-k/download-url` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/market-dumps.md) |
| `Client.Dumps.DailyK10DDownloadURL` | `GET /api/dump/market-dumps/daily-k-10d/download-url` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/market-dumps.md) |
| `Client.Dumps.AdjustmentFactorsDownloadURL` | `GET /api/dump/market-dumps/adjustment-factors/download-url` | [文档](https://github.com/Hithink-Tech-Org/Financial-API/blob/main/docs/api/market-dumps.md) |

## 未纳入的接口

仓库目录中标记为“端内专用”的接口没有生成可调用方法，例如资金流向、高频动向、筹码形态、部分新增概念与事件检索。官方说明这些能力不属于公开 REST 接入范围，API Key 不具备调用授权。请不要通过伪造路由或自动重试绕过权限。

## 参数说明

每个方法都接收 `context.Context` 和 `hithinkfinance.Params`（即 `url.Values`）。将官方文档中的 query 参数照原样传入；多个股票代码若要求逗号分隔，就传成一个字符串。这个设计避免 SDK 对服务端不断变化的可选参数作错误假设。
