package hithinkfinance

// Endpoint identifies a documented public REST endpoint.
type Endpoint string

const EndpointMetaTickersList Endpoint = "/api/meta/tickers/list"
const EndpointMetaTickersSearch Endpoint = "/api/meta/tickers/search"
const EndpointAShareCalendarTradingDays Endpoint = "/api/a-share/calendar/trading-days"
const EndpointAShareIPOCalendarList Endpoint = "/api/a-share/ipo/calendar-list"
const EndpointASharePricesSnapshot Endpoint = "/api/a-share/prices/snapshot"
const EndpointASharePricesHistorical Endpoint = "/api/a-share/prices/historical"
const EndpointASharePricesHistoricalBatch Endpoint = "/api/a-share/prices/historical-batch"
const EndpointAShareFinancialsIndicators Endpoint = "/api/a-share/financials/indicators"
const EndpointAShareFinancialsIncomeStatements Endpoint = "/api/a-share/financials/income-statements"
const EndpointAShareFinancialsBalanceSheets Endpoint = "/api/a-share/financials/balance-sheets"
const EndpointAShareFinancialsCashFlowStatements Endpoint = "/api/a-share/financials/cash-flow-statements"
const EndpointAShareFinancialsIncomeStatementsBatch Endpoint = "/api/a-share/financials/income-statements-batch"
const EndpointAShareFinancialsBalanceSheetsBatch Endpoint = "/api/a-share/financials/balance-sheets-batch"
const EndpointAShareFinancialsCashFlowStatementsBatch Endpoint = "/api/a-share/financials/cash-flow-statements-batch"
const EndpointAShareSpecialDataDragonTigerList Endpoint = "/api/a-share/special-data/dragon-tiger-list"
const EndpointAShareSpecialDataLimitUpStatistics Endpoint = "/api/a-share/special-data/limit-up-statistics"
const EndpointAShareSpecialDataDragonTigerStockInstitution Endpoint = "/api/a-share/special-data/dragon-tiger-stock-institution"
const EndpointAShareSpecialDataAbnormalMonitorList Endpoint = "/api/a-share/special-data/abnormal-monitor-list"
const EndpointAShareSpecialDataAnomalyAnalysisList Endpoint = "/api/a-share/special-data/anomaly-analysis-list"
const EndpointAShareSpecialDataAnomalyAnalysisStock Endpoint = "/api/a-share/special-data/anomaly-analysis-stock"
const EndpointAShareAuctionSnapshot Endpoint = "/api/a-share/auction/snapshot"
const EndpointAShareAuctionShortTermBenchmark Endpoint = "/api/a-share/auction/short-term-benchmark"
const EndpointAShareSpecialDataSkyrocketList Endpoint = "/api/a-share/special-data/skyrocket-list"
const EndpointAShareSpecialDataHotStockList Endpoint = "/api/a-share/special-data/hot-stock-list"
const EndpointAShareSpecialDataHotStockListHistory Endpoint = "/api/a-share/special-data/hot-stock-list-history"
const EndpointAShareSpecialDataHotStockRankTrend Endpoint = "/api/a-share/special-data/hot-stock-rank-trend"
const EndpointAShareSpecialDataLimitUpPool Endpoint = "/api/a-share/special-data/limit-up-pool"
const EndpointAShareSpecialDataLimitDownPool Endpoint = "/api/a-share/special-data/limit-down-pool"
const EndpointAShareSpecialDataLimitBreakPool Endpoint = "/api/a-share/special-data/limit-break-pool"
const EndpointAShareSpecialDataLimitUpLadder Endpoint = "/api/a-share/special-data/limit-up-ladder"
const EndpointAShareSpecialDataDragonTigerDepartmentClassicRecord Endpoint = "/api/a-share/special-data/dragon-tiger-department-classic-record"
const EndpointAShareSpecialDataDragonTigerDepartmentHistory Endpoint = "/api/a-share/special-data/dragon-tiger-department-history"
const EndpointAShareSpecialDataAuctionStockOpportunities Endpoint = "/api/a-share/special-data/auction-stock-opportunities"
const EndpointAShareSpecialDataAuctionOpportunityDates Endpoint = "/api/a-share/special-data/auction-opportunity-dates"
const EndpointAShareValuationsSnapshot Endpoint = "/api/a-share/valuations/snapshot"
const EndpointAShareCorporateActionsAdjustmentFactors Endpoint = "/api/a-share/corporate-actions/adjustment-factors"
const EndpointIndexCatalogThsIndexList Endpoint = "/api/a-share-index/catalog/ths-index-list"
const EndpointIndexConstituentsThsStockList Endpoint = "/api/a-share-index/constituents/ths-stock-list"
const EndpointIndexPricesSnapshot Endpoint = "/api/a-share-index/prices/snapshot"
const EndpointIndexPricesHistorical Endpoint = "/api/a-share-index/prices/historical"
const EndpointIndexPricesHistoricalBatch Endpoint = "/api/a-share-index/prices/historical-batch"
const EndpointHKShareIPOApplicationList Endpoint = "/api/hk-share/ipo/application-list"
const EndpointHKShareIPOCalendarList Endpoint = "/api/hk-share/ipo/calendar-list"
const EndpointHKShareIPOIssueDetail Endpoint = "/api/hk-share/ipo/issue-detail"
const EndpointFundCompaniesDetail Endpoint = "/api/fund/companies/detail"
const EndpointFundProfileDetail Endpoint = "/api/fund/profile/detail"
const EndpointFundMarketSnapshot Endpoint = "/api/fund/market/snapshot"
const EndpointFundMarketHistorical Endpoint = "/api/fund/market/historical"
const EndpointFundMarketHistoricalBatch Endpoint = "/api/fund/market/historical-batch"
const EndpointFundFinancialsIndicators Endpoint = "/api/fund/financials/indicators"
const EndpointFundFinancialsIncomeStatements Endpoint = "/api/fund/financials/income-statements"
const EndpointFundFinancialsBalanceSheets Endpoint = "/api/fund/financials/balance-sheets"
const EndpointFundPerformanceNAV Endpoint = "/api/fund/performance/nav"
const EndpointFundPerformanceNAVSnapshot Endpoint = "/api/fund/performance/nav-snapshot"
const EndpointFundPerformanceNAVVolatility Endpoint = "/api/fund/performance/nav-volatility"
const EndpointFundPerformanceReturns Endpoint = "/api/fund/performance/returns"
const EndpointFundPerformanceIndicatorsHistorical Endpoint = "/api/fund/performance/indicators-historical"
const EndpointFundPerformanceDrawdowns Endpoint = "/api/fund/performance/drawdowns"
const EndpointFundPortfolioHoldings Endpoint = "/api/fund/portfolio/holdings"
const EndpointFundPortfolioStockHistory Endpoint = "/api/fund/portfolio/stock-history"
const EndpointFundPortfolioBondHistory Endpoint = "/api/fund/portfolio/bond-history"
const EndpointFundPortfolioStockReportDates Endpoint = "/api/fund/portfolio/stock-report-dates"
const EndpointFundPortfolioBondReportDates Endpoint = "/api/fund/portfolio/bond-report-dates"
const EndpointFundPortfolioAssetAllocation Endpoint = "/api/fund/portfolio/asset-allocation"
const EndpointFundPortfolioIndustryAllocation Endpoint = "/api/fund/portfolio/industry-allocation"
const EndpointFundHoldersDetail Endpoint = "/api/fund/holders/detail"
const EndpointFundHoldersTop Endpoint = "/api/fund/holders/top"
const EndpointFundManagersInvestmentStyle Endpoint = "/api/fund/managers/investment-style"
const EndpointFundManagersPerformance Endpoint = "/api/fund/managers/performance"
const EndpointFundManagersExperience Endpoint = "/api/fund/managers/experience"
const EndpointFundManagersDetail Endpoint = "/api/fund/managers/detail"
const EndpointFundBacktestResult Endpoint = "/api/fund/backtest/result"
const EndpointFundBacktestIndicators Endpoint = "/api/fund/backtest/indicators"
const EndpointFundQuotaSummary Endpoint = "/api/fund/quota/summary"
const EndpointFundQuotaList Endpoint = "/api/fund/quota/list"
const EndpointFundNewsArticleList Endpoint = "/api/fund/news/article-list"
const EndpointFundOfferingsList Endpoint = "/api/fund/offerings/list"
const EndpointFundDiagnosticsDetail Endpoint = "/api/fund/diagnostics/detail"
const EndpointFundCorporateActionsDividends Endpoint = "/api/fund/corporate-actions/dividends"
const EndpointFuturesCalendarTradingSchedule Endpoint = "/api/futures/calendar/trading-schedule"
const EndpointFuturesCalendarSessionTimeline Endpoint = "/api/futures/calendar/session-timeline"
const EndpointFuturesVarietiesList Endpoint = "/api/futures/varieties/list"
const EndpointFuturesVarietyPlatesList Endpoint = "/api/futures/variety-plates/list"
const EndpointFuturesContractsDetail Endpoint = "/api/futures/contracts/detail"
const EndpointFuturesContractsList Endpoint = "/api/futures/contracts/list"
const EndpointFuturesPricesIntraday Endpoint = "/api/futures/prices/intraday"
const EndpointFuturesPricesDaily Endpoint = "/api/futures/prices/daily"
const EndpointFuturesPositionsVarietyDaily Endpoint = "/api/futures/positions/variety-daily"
const EndpointFuturesPositionsCompanyVarietyDaily Endpoint = "/api/futures/positions/company-variety-daily"
const EndpointFuturesPositionsContractDaily Endpoint = "/api/futures/positions/contract-daily"
const EndpointFuturesPositionsContractHistorical Endpoint = "/api/futures/positions/contract-historical"
const EndpointFuturesPositionsCompanyList Endpoint = "/api/futures/positions/company-list"
const EndpointFuturesBasisMainContinuousLatest Endpoint = "/api/futures/basis/main-continuous-latest"
const EndpointFuturesBasisHistorical Endpoint = "/api/futures/basis/historical"
const EndpointFuturesWarehouseReceiptsHistorical Endpoint = "/api/futures/warehouse-receipts/historical"
const EndpointFuturesContractsMainContinuousList Endpoint = "/api/futures/contracts/main-continuous-list"
const EndpointFuturesContractsMainList Endpoint = "/api/futures/contracts/main-list"
const EndpointFuturesContractsSecondaryMainList Endpoint = "/api/futures/contracts/secondary-main-list"
const EndpointFuturesContractsCommodityIndexList Endpoint = "/api/futures/contracts/commodity-index-list"
const EndpointOptionsCalendarSessionTimeline Endpoint = "/api/options/calendar/session-timeline"
const EndpointOptionsVarietiesList Endpoint = "/api/options/varieties/list"
const EndpointOptionsContractsDetail Endpoint = "/api/options/contracts/detail"
const EndpointOptionsContractsList Endpoint = "/api/options/contracts/list"
const EndpointOptionsPricesIntraday Endpoint = "/api/options/prices/intraday"
const EndpointOptionsPricesDaily Endpoint = "/api/options/prices/daily"
const EndpointNewsArticleDetail Endpoint = "/api/news/article/detail"
const EndpointNewsTopicHotList Endpoint = "/api/news/topic/hot-list"
const EndpointNewsAnomalyAnalysis Endpoint = "/api/news/anomaly/analysis"
const EndpointNewsStockTimelineList Endpoint = "/api/news/stock/timeline-list"
const EndpointNewsFlashList Endpoint = "/api/news/flash/list"
const EndpointNewsFlashRefresh Endpoint = "/api/news/flash/refresh"
const EndpointNewsNoticeList Endpoint = "/api/news/notice/list"
const EndpointNewsNoticeDetail Endpoint = "/api/news/notice/detail"
const EndpointDumpsDailyKDownloadURL Endpoint = "/api/dump/market-dumps/daily-k/download-url"
const EndpointDumpsDailyK10DDownloadURL Endpoint = "/api/dump/market-dumps/daily-k-10d/download-url"
const EndpointDumpsAdjustmentFactorsDownloadURL Endpoint = "/api/dump/market-dumps/adjustment-factors/download-url"

// EndpointInfo describes one endpoint in the public REST catalog.
type EndpointInfo struct {
	Name   string
	Group  string
	Method string
	Path   string
	Access string
	Doc    string
}

// Endpoints returns a copy of the public endpoint catalog. All endpoints currently use GET.
func Endpoints() []EndpointInfo {
	return append([]EndpointInfo(nil), endpointCatalog...)
}

var endpointCatalog = []EndpointInfo{
	{Name: "TickersList", Group: "Meta", Method: "GET", Path: "/api/meta/tickers/list", Access: "public", Doc: "meta/tickers-list.md"},
	{Name: "TickersSearch", Group: "Meta", Method: "GET", Path: "/api/meta/tickers/search", Access: "public", Doc: "meta/tickers-search.md"},
	{Name: "CalendarTradingDays", Group: "AShare", Method: "GET", Path: "/api/a-share/calendar/trading-days", Access: "public", Doc: "a-share/calendar-trading-days.md"},
	{Name: "IPOCalendarList", Group: "AShare", Method: "GET", Path: "/api/a-share/ipo/calendar-list", Access: "public", Doc: "a-share/ipo-calendar-list.md"},
	{Name: "PricesSnapshot", Group: "AShare", Method: "GET", Path: "/api/a-share/prices/snapshot", Access: "public", Doc: "a-share/prices.md#prices-snapshot"},
	{Name: "PricesHistorical", Group: "AShare", Method: "GET", Path: "/api/a-share/prices/historical", Access: "public", Doc: "a-share/prices.md#prices-historical"},
	{Name: "PricesHistoricalBatch", Group: "AShare", Method: "GET", Path: "/api/a-share/prices/historical-batch", Access: "public", Doc: "a-share/prices.md#prices-historical-batch"},
	{Name: "FinancialsIndicators", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/indicators", Access: "public", Doc: "a-share/financials-indicators.md"},
	{Name: "FinancialsIncomeStatements", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/income-statements", Access: "public", Doc: "a-share/financials.md#financials-income-statements"},
	{Name: "FinancialsBalanceSheets", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/balance-sheets", Access: "public", Doc: "a-share/financials.md#financials-balance-sheets"},
	{Name: "FinancialsCashFlowStatements", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/cash-flow-statements", Access: "public", Doc: "a-share/financials.md#financials-cash-flow-statements"},
	{Name: "FinancialsIncomeStatementsBatch", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/income-statements-batch", Access: "public", Doc: "a-share/financials.md#financials-income-statements-batch"},
	{Name: "FinancialsBalanceSheetsBatch", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/balance-sheets-batch", Access: "public", Doc: "a-share/financials.md#financials-balance-sheets-batch"},
	{Name: "FinancialsCashFlowStatementsBatch", Group: "AShare", Method: "GET", Path: "/api/a-share/financials/cash-flow-statements-batch", Access: "public", Doc: "a-share/financials.md#financials-cash-flow-statements-batch"},
	{Name: "SpecialDataDragonTigerList", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/dragon-tiger-list", Access: "public", Doc: "a-share/special-data-dragon-tiger-list.md"},
	{Name: "SpecialDataLimitUpStatistics", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/limit-up-statistics", Access: "public", Doc: "a-share/special-data-limit-up-statistics.md"},
	{Name: "SpecialDataDragonTigerStockInstitution", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/dragon-tiger-stock-institution", Access: "public", Doc: "a-share/special-data-dragon-tiger-stock-institution.md"},
	{Name: "SpecialDataAbnormalMonitorList", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/abnormal-monitor-list", Access: "public", Doc: "a-share/special-data-abnormal-monitor-list.md"},
	{Name: "SpecialDataAnomalyAnalysisList", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/anomaly-analysis-list", Access: "public", Doc: "a-share/anomaly-analysis.md#special-data-anomaly-analysis-list"},
	{Name: "SpecialDataAnomalyAnalysisStock", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/anomaly-analysis-stock", Access: "public", Doc: "a-share/anomaly-analysis.md#special-data-anomaly-analysis-stock"},
	{Name: "AuctionSnapshot", Group: "AShare", Method: "GET", Path: "/api/a-share/auction/snapshot", Access: "public", Doc: "a-share/auction.md#auction-snapshot"},
	{Name: "AuctionShortTermBenchmark", Group: "AShare", Method: "GET", Path: "/api/a-share/auction/short-term-benchmark", Access: "public", Doc: "a-share/auction.md#auction-short-term-benchmark"},
	{Name: "SpecialDataSkyrocketList", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/skyrocket-list", Access: "public", Doc: "a-share/hot-list-data.md#special-data-skyrocket-list"},
	{Name: "SpecialDataHotStockList", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/hot-stock-list", Access: "public", Doc: "a-share/hot-list-data.md#special-data-hot-stock-list"},
	{Name: "SpecialDataHotStockListHistory", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/hot-stock-list-history", Access: "public", Doc: "a-share/hot-list-data.md#special-data-hot-stock-list-history"},
	{Name: "SpecialDataHotStockRankTrend", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/hot-stock-rank-trend", Access: "public", Doc: "a-share/hot-list-data.md#special-data-hot-stock-rank-trend"},
	{Name: "SpecialDataLimitUpPool", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/limit-up-pool", Access: "public", Doc: "a-share/limit-up-data.md#special-data-limit-up-pool"},
	{Name: "SpecialDataLimitDownPool", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/limit-down-pool", Access: "public", Doc: "a-share/limit-up-data.md#special-data-limit-down-pool"},
	{Name: "SpecialDataLimitBreakPool", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/limit-break-pool", Access: "public", Doc: "a-share/limit-up-data.md#special-data-limit-break-pool"},
	{Name: "SpecialDataLimitUpLadder", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/limit-up-ladder", Access: "public", Doc: "a-share/limit-up-data.md#special-data-limit-up-ladder"},
	{Name: "SpecialDataDragonTigerDepartmentClassicRecord", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/dragon-tiger-department-classic-record", Access: "public", Doc: "a-share/dragon-tiger-department.md#special-data-dragon-tiger-department-classic-record"},
	{Name: "SpecialDataDragonTigerDepartmentHistory", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/dragon-tiger-department-history", Access: "public", Doc: "a-share/dragon-tiger-department.md#special-data-dragon-tiger-department-history"},
	{Name: "SpecialDataAuctionStockOpportunities", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/auction-stock-opportunities", Access: "public", Doc: "a-share/auction-opportunities.md#special-data-auction-stock-opportunities"},
	{Name: "SpecialDataAuctionOpportunityDates", Group: "AShare", Method: "GET", Path: "/api/a-share/special-data/auction-opportunity-dates", Access: "public", Doc: "a-share/auction-opportunities.md#special-data-auction-opportunity-dates"},
	{Name: "ValuationsSnapshot", Group: "AShare", Method: "GET", Path: "/api/a-share/valuations/snapshot", Access: "public", Doc: "a-share/valuations-snapshot.md"},
	{Name: "CorporateActionsAdjustmentFactors", Group: "AShare", Method: "GET", Path: "/api/a-share/corporate-actions/adjustment-factors", Access: "public", Doc: "a-share/corporate-actions-adjustment-factors.md"},
	{Name: "CatalogThsIndexList", Group: "Index", Method: "GET", Path: "/api/a-share-index/catalog/ths-index-list", Access: "public", Doc: "index/a-share-index.md#catalog-ths-index-list"},
	{Name: "ConstituentsThsStockList", Group: "Index", Method: "GET", Path: "/api/a-share-index/constituents/ths-stock-list", Access: "public", Doc: "index/a-share-index.md#constituents-ths-stock-list"},
	{Name: "PricesSnapshot", Group: "Index", Method: "GET", Path: "/api/a-share-index/prices/snapshot", Access: "public", Doc: "index/a-share-index.md#prices-snapshot"},
	{Name: "PricesHistorical", Group: "Index", Method: "GET", Path: "/api/a-share-index/prices/historical", Access: "public", Doc: "index/a-share-index.md#prices-historical"},
	{Name: "PricesHistoricalBatch", Group: "Index", Method: "GET", Path: "/api/a-share-index/prices/historical-batch", Access: "public", Doc: "index/a-share-index.md#prices-historical-batch"},
	{Name: "IPOApplicationList", Group: "HKShare", Method: "GET", Path: "/api/hk-share/ipo/application-list", Access: "public", Doc: "hk-share/hk-share-ipo.md#ipo-application-list"},
	{Name: "IPOCalendarList", Group: "HKShare", Method: "GET", Path: "/api/hk-share/ipo/calendar-list", Access: "public", Doc: "hk-share/hk-share-ipo.md#ipo-calendar-list"},
	{Name: "IPOIssueDetail", Group: "HKShare", Method: "GET", Path: "/api/hk-share/ipo/issue-detail", Access: "public", Doc: "hk-share/hk-share-ipo.md#ipo-issue-detail"},
	{Name: "CompaniesDetail", Group: "Fund", Method: "GET", Path: "/api/fund/companies/detail", Access: "public", Doc: "fund/companies-detail.md"},
	{Name: "ProfileDetail", Group: "Fund", Method: "GET", Path: "/api/fund/profile/detail", Access: "public", Doc: "fund/profile-detail.md"},
	{Name: "MarketSnapshot", Group: "Fund", Method: "GET", Path: "/api/fund/market/snapshot", Access: "public", Doc: "fund/fund-market.md#market-snapshot"},
	{Name: "MarketHistorical", Group: "Fund", Method: "GET", Path: "/api/fund/market/historical", Access: "public", Doc: "fund/fund-market.md#market-historical"},
	{Name: "MarketHistoricalBatch", Group: "Fund", Method: "GET", Path: "/api/fund/market/historical-batch", Access: "public", Doc: "fund/fund-market.md#market-historical-batch"},
	{Name: "FinancialsIndicators", Group: "Fund", Method: "GET", Path: "/api/fund/financials/indicators", Access: "public", Doc: "fund/fund-financials.md#financials-indicators"},
	{Name: "FinancialsIncomeStatements", Group: "Fund", Method: "GET", Path: "/api/fund/financials/income-statements", Access: "public", Doc: "fund/fund-financials.md#financials-income-statements"},
	{Name: "FinancialsBalanceSheets", Group: "Fund", Method: "GET", Path: "/api/fund/financials/balance-sheets", Access: "public", Doc: "fund/fund-financials.md#financials-balance-sheets"},
	{Name: "PerformanceNAV", Group: "Fund", Method: "GET", Path: "/api/fund/performance/nav", Access: "public", Doc: "fund/fund-performance.md#performance-nav"},
	{Name: "PerformanceNAVSnapshot", Group: "Fund", Method: "GET", Path: "/api/fund/performance/nav-snapshot", Access: "public", Doc: "fund/fund-performance.md#performance-nav-snapshot"},
	{Name: "PerformanceNAVVolatility", Group: "Fund", Method: "GET", Path: "/api/fund/performance/nav-volatility", Access: "public", Doc: "fund/fund-performance.md#performance-nav-volatility"},
	{Name: "PerformanceReturns", Group: "Fund", Method: "GET", Path: "/api/fund/performance/returns", Access: "public", Doc: "fund/fund-performance.md#performance-returns"},
	{Name: "PerformanceIndicatorsHistorical", Group: "Fund", Method: "GET", Path: "/api/fund/performance/indicators-historical", Access: "public", Doc: "fund/fund-performance.md#performance-indicators-historical"},
	{Name: "PerformanceDrawdowns", Group: "Fund", Method: "GET", Path: "/api/fund/performance/drawdowns", Access: "public", Doc: "fund/fund-performance.md#performance-drawdowns"},
	{Name: "PortfolioHoldings", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/holdings", Access: "public", Doc: "fund/portfolio-holdings.md"},
	{Name: "PortfolioStockHistory", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/stock-history", Access: "public", Doc: "fund/fund-portfolio.md#portfolio-stock-history"},
	{Name: "PortfolioBondHistory", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/bond-history", Access: "public", Doc: "fund/fund-portfolio.md#portfolio-bond-history"},
	{Name: "PortfolioStockReportDates", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/stock-report-dates", Access: "public", Doc: "fund/fund-portfolio.md#portfolio-stock-report-dates"},
	{Name: "PortfolioBondReportDates", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/bond-report-dates", Access: "public", Doc: "fund/fund-portfolio.md#portfolio-bond-report-dates"},
	{Name: "PortfolioAssetAllocation", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/asset-allocation", Access: "public", Doc: "fund/fund-portfolio.md#portfolio-asset-allocation"},
	{Name: "PortfolioIndustryAllocation", Group: "Fund", Method: "GET", Path: "/api/fund/portfolio/industry-allocation", Access: "public", Doc: "fund/fund-portfolio.md#portfolio-industry-allocation"},
	{Name: "HoldersDetail", Group: "Fund", Method: "GET", Path: "/api/fund/holders/detail", Access: "public", Doc: "fund/fund-holders.md#holders-detail"},
	{Name: "HoldersTop", Group: "Fund", Method: "GET", Path: "/api/fund/holders/top", Access: "public", Doc: "fund/fund-holders.md#holders-top"},
	{Name: "ManagersInvestmentStyle", Group: "Fund", Method: "GET", Path: "/api/fund/managers/investment-style", Access: "public", Doc: "fund/fund-managers.md#managers-investment-style"},
	{Name: "ManagersPerformance", Group: "Fund", Method: "GET", Path: "/api/fund/managers/performance", Access: "public", Doc: "fund/fund-managers.md#managers-performance"},
	{Name: "ManagersExperience", Group: "Fund", Method: "GET", Path: "/api/fund/managers/experience", Access: "public", Doc: "fund/fund-managers.md#managers-experience"},
	{Name: "ManagersDetail", Group: "Fund", Method: "GET", Path: "/api/fund/managers/detail", Access: "public", Doc: "fund/fund-managers.md#managers-detail"},
	{Name: "BacktestResult", Group: "Fund", Method: "GET", Path: "/api/fund/backtest/result", Access: "public", Doc: "fund/fund-backtest.md#backtest-result"},
	{Name: "BacktestIndicators", Group: "Fund", Method: "GET", Path: "/api/fund/backtest/indicators", Access: "public", Doc: "fund/fund-backtest.md#backtest-indicators"},
	{Name: "QuotaSummary", Group: "Fund", Method: "GET", Path: "/api/fund/quota/summary", Access: "public", Doc: "fund/fund-quota.md#quota-summary"},
	{Name: "QuotaList", Group: "Fund", Method: "GET", Path: "/api/fund/quota/list", Access: "public", Doc: "fund/fund-quota.md#quota-list"},
	{Name: "NewsArticleList", Group: "Fund", Method: "GET", Path: "/api/fund/news/article-list", Access: "public", Doc: "fund/news-article-list.md"},
	{Name: "OfferingsList", Group: "Fund", Method: "GET", Path: "/api/fund/offerings/list", Access: "public", Doc: "fund/offerings-list.md"},
	{Name: "DiagnosticsDetail", Group: "Fund", Method: "GET", Path: "/api/fund/diagnostics/detail", Access: "public", Doc: "fund/diagnostics-detail.md"},
	{Name: "CorporateActionsDividends", Group: "Fund", Method: "GET", Path: "/api/fund/corporate-actions/dividends", Access: "public", Doc: "fund/corporate-actions-dividends.md"},
	{Name: "CalendarTradingSchedule", Group: "Futures", Method: "GET", Path: "/api/futures/calendar/trading-schedule", Access: "public", Doc: "futures/calendar-trading-schedule.md"},
	{Name: "CalendarSessionTimeline", Group: "Futures", Method: "GET", Path: "/api/futures/calendar/session-timeline", Access: "public", Doc: "futures/calendar-session-timeline.md"},
	{Name: "VarietiesList", Group: "Futures", Method: "GET", Path: "/api/futures/varieties/list", Access: "public", Doc: "futures/varieties-list.md"},
	{Name: "VarietyPlatesList", Group: "Futures", Method: "GET", Path: "/api/futures/variety-plates/list", Access: "public", Doc: "futures/variety-plates-list.md"},
	{Name: "ContractsDetail", Group: "Futures", Method: "GET", Path: "/api/futures/contracts/detail", Access: "public", Doc: "futures/futures-reference.md#contracts-detail"},
	{Name: "ContractsList", Group: "Futures", Method: "GET", Path: "/api/futures/contracts/list", Access: "public", Doc: "futures/futures-reference.md#contracts-list"},
	{Name: "PricesIntraday", Group: "Futures", Method: "GET", Path: "/api/futures/prices/intraday", Access: "public", Doc: "futures/futures-prices.md#prices-intraday"},
	{Name: "PricesDaily", Group: "Futures", Method: "GET", Path: "/api/futures/prices/daily", Access: "public", Doc: "futures/futures-prices.md#prices-daily"},
	{Name: "PositionsVarietyDaily", Group: "Futures", Method: "GET", Path: "/api/futures/positions/variety-daily", Access: "public", Doc: "futures/futures-positions.md#positions-variety-daily"},
	{Name: "PositionsCompanyVarietyDaily", Group: "Futures", Method: "GET", Path: "/api/futures/positions/company-variety-daily", Access: "public", Doc: "futures/futures-positions.md#positions-company-variety-daily"},
	{Name: "PositionsContractDaily", Group: "Futures", Method: "GET", Path: "/api/futures/positions/contract-daily", Access: "public", Doc: "futures/futures-positions.md#positions-contract-daily"},
	{Name: "PositionsContractHistorical", Group: "Futures", Method: "GET", Path: "/api/futures/positions/contract-historical", Access: "public", Doc: "futures/futures-positions.md#positions-contract-historical"},
	{Name: "PositionsCompanyList", Group: "Futures", Method: "GET", Path: "/api/futures/positions/company-list", Access: "public", Doc: "futures/futures-positions.md#positions-company-list"},
	{Name: "BasisMainContinuousLatest", Group: "Futures", Method: "GET", Path: "/api/futures/basis/main-continuous-latest", Access: "public", Doc: "futures/futures-basis.md#basis-main-continuous-latest"},
	{Name: "BasisHistorical", Group: "Futures", Method: "GET", Path: "/api/futures/basis/historical", Access: "public", Doc: "futures/futures-basis.md#basis-historical"},
	{Name: "WarehouseReceiptsHistorical", Group: "Futures", Method: "GET", Path: "/api/futures/warehouse-receipts/historical", Access: "public", Doc: "futures/warehouse-receipts-historical.md"},
	{Name: "ContractsMainContinuousList", Group: "Futures", Method: "GET", Path: "/api/futures/contracts/main-continuous-list", Access: "public", Doc: "futures/futures-contracts-extended.md#contracts-main-continuous-list"},
	{Name: "ContractsMainList", Group: "Futures", Method: "GET", Path: "/api/futures/contracts/main-list", Access: "public", Doc: "futures/futures-contracts-extended.md#contracts-main-list"},
	{Name: "ContractsSecondaryMainList", Group: "Futures", Method: "GET", Path: "/api/futures/contracts/secondary-main-list", Access: "public", Doc: "futures/futures-contracts-extended.md#contracts-secondary-main-list"},
	{Name: "ContractsCommodityIndexList", Group: "Futures", Method: "GET", Path: "/api/futures/contracts/commodity-index-list", Access: "public", Doc: "futures/futures-contracts-extended.md#contracts-commodity-index-list"},
	{Name: "CalendarSessionTimeline", Group: "Options", Method: "GET", Path: "/api/options/calendar/session-timeline", Access: "public", Doc: "options/calendar-session-timeline.md"},
	{Name: "VarietiesList", Group: "Options", Method: "GET", Path: "/api/options/varieties/list", Access: "public", Doc: "options/varieties-list.md"},
	{Name: "ContractsDetail", Group: "Options", Method: "GET", Path: "/api/options/contracts/detail", Access: "public", Doc: "options/options-reference.md#contracts-detail"},
	{Name: "ContractsList", Group: "Options", Method: "GET", Path: "/api/options/contracts/list", Access: "public", Doc: "options/options-reference.md#contracts-list"},
	{Name: "PricesIntraday", Group: "Options", Method: "GET", Path: "/api/options/prices/intraday", Access: "public", Doc: "options/options-prices.md#prices-intraday"},
	{Name: "PricesDaily", Group: "Options", Method: "GET", Path: "/api/options/prices/daily", Access: "public", Doc: "options/options-prices.md#prices-daily"},
	{Name: "ArticleDetail", Group: "News", Method: "GET", Path: "/api/news/article/detail", Access: "public", Doc: "news/article-detail.md"},
	{Name: "TopicHotList", Group: "News", Method: "GET", Path: "/api/news/topic/hot-list", Access: "public", Doc: "news/topic-hot-list.md"},
	{Name: "AnomalyAnalysis", Group: "News", Method: "GET", Path: "/api/news/anomaly/analysis", Access: "public", Doc: "news/anomaly-analysis.md"},
	{Name: "StockTimelineList", Group: "News", Method: "GET", Path: "/api/news/stock/timeline-list", Access: "public", Doc: "news/stock-timeline-list.md"},
	{Name: "FlashList", Group: "News", Method: "GET", Path: "/api/news/flash/list", Access: "public", Doc: "news/news-flash.md#flash-list"},
	{Name: "FlashRefresh", Group: "News", Method: "GET", Path: "/api/news/flash/refresh", Access: "public", Doc: "news/news-flash.md#flash-refresh"},
	{Name: "NoticeList", Group: "News", Method: "GET", Path: "/api/news/notice/list", Access: "public", Doc: "news/news-notice.md#notice-list"},
	{Name: "NoticeDetail", Group: "News", Method: "GET", Path: "/api/news/notice/detail", Access: "public", Doc: "news/news-notice.md#notice-detail"},
	{Name: "DailyKDownloadURL", Group: "Dumps", Method: "GET", Path: "/api/dump/market-dumps/daily-k/download-url", Access: "public", Doc: "market-dumps.md"},
	{Name: "DailyK10DDownloadURL", Group: "Dumps", Method: "GET", Path: "/api/dump/market-dumps/daily-k-10d/download-url", Access: "public", Doc: "market-dumps.md"},
	{Name: "AdjustmentFactorsDownloadURL", Group: "Dumps", Method: "GET", Path: "/api/dump/market-dumps/adjustment-factors/download-url", Access: "public", Doc: "market-dumps.md"},
}
