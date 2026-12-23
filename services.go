package hithinkfinance

import "context"

// MetaService exposes the Meta endpoints.
type MetaService struct{ client *Client }

// AShareService exposes the AShare endpoints.
type AShareService struct{ client *Client }

// IndexService exposes the Index endpoints.
type IndexService struct{ client *Client }

// HKShareService exposes the HKShare endpoints.
type HKShareService struct{ client *Client }

// FundService exposes the Fund endpoints.
type FundService struct{ client *Client }

// FuturesService exposes the Futures endpoints.
type FuturesService struct{ client *Client }

// OptionsService exposes the Options endpoints.
type OptionsService struct{ client *Client }

// NewsService exposes the News endpoints.
type NewsService struct{ client *Client }

// DumpsService exposes the Dumps endpoints.
type DumpsService struct{ client *Client }

// TickersList calls GET /api/meta/tickers/list.
func (s *MetaService) TickersList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointMetaTickersList, params)
}

// TickersSearch calls GET /api/meta/tickers/search.
func (s *MetaService) TickersSearch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointMetaTickersSearch, params)
}

// CalendarTradingDays calls GET /api/a-share/calendar/trading-days.
func (s *AShareService) CalendarTradingDays(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareCalendarTradingDays, params)
}

// IPOCalendarList calls GET /api/a-share/ipo/calendar-list.
func (s *AShareService) IPOCalendarList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareIPOCalendarList, params)
}

// PricesSnapshot calls GET /api/a-share/prices/snapshot.
func (s *AShareService) PricesSnapshot(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointASharePricesSnapshot, params)
}

// PricesHistorical calls GET /api/a-share/prices/historical.
func (s *AShareService) PricesHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointASharePricesHistorical, params)
}

// PricesHistoricalBatch calls GET /api/a-share/prices/historical-batch.
func (s *AShareService) PricesHistoricalBatch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointASharePricesHistoricalBatch, params)
}

// FinancialsIndicators calls GET /api/a-share/financials/indicators.
func (s *AShareService) FinancialsIndicators(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsIndicators, params)
}

// FinancialsIncomeStatements calls GET /api/a-share/financials/income-statements.
func (s *AShareService) FinancialsIncomeStatements(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsIncomeStatements, params)
}

// FinancialsBalanceSheets calls GET /api/a-share/financials/balance-sheets.
func (s *AShareService) FinancialsBalanceSheets(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsBalanceSheets, params)
}

// FinancialsCashFlowStatements calls GET /api/a-share/financials/cash-flow-statements.
func (s *AShareService) FinancialsCashFlowStatements(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsCashFlowStatements, params)
}

// FinancialsIncomeStatementsBatch calls GET /api/a-share/financials/income-statements-batch.
func (s *AShareService) FinancialsIncomeStatementsBatch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsIncomeStatementsBatch, params)
}

// FinancialsBalanceSheetsBatch calls GET /api/a-share/financials/balance-sheets-batch.
func (s *AShareService) FinancialsBalanceSheetsBatch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsBalanceSheetsBatch, params)
}

// FinancialsCashFlowStatementsBatch calls GET /api/a-share/financials/cash-flow-statements-batch.
func (s *AShareService) FinancialsCashFlowStatementsBatch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareFinancialsCashFlowStatementsBatch, params)
}

// SpecialDataDragonTigerList calls GET /api/a-share/special-data/dragon-tiger-list.
func (s *AShareService) SpecialDataDragonTigerList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataDragonTigerList, params)
}

// SpecialDataLimitUpStatistics calls GET /api/a-share/special-data/limit-up-statistics.
func (s *AShareService) SpecialDataLimitUpStatistics(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataLimitUpStatistics, params)
}

// SpecialDataDragonTigerStockInstitution calls GET /api/a-share/special-data/dragon-tiger-stock-institution.
func (s *AShareService) SpecialDataDragonTigerStockInstitution(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataDragonTigerStockInstitution, params)
}

// SpecialDataAbnormalMonitorList calls GET /api/a-share/special-data/abnormal-monitor-list.
func (s *AShareService) SpecialDataAbnormalMonitorList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataAbnormalMonitorList, params)
}

// SpecialDataAnomalyAnalysisList calls GET /api/a-share/special-data/anomaly-analysis-list.
func (s *AShareService) SpecialDataAnomalyAnalysisList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataAnomalyAnalysisList, params)
}

// SpecialDataAnomalyAnalysisStock calls GET /api/a-share/special-data/anomaly-analysis-stock.
func (s *AShareService) SpecialDataAnomalyAnalysisStock(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataAnomalyAnalysisStock, params)
}

// AuctionSnapshot calls GET /api/a-share/auction/snapshot.
func (s *AShareService) AuctionSnapshot(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareAuctionSnapshot, params)
}

// AuctionShortTermBenchmark calls GET /api/a-share/auction/short-term-benchmark.
func (s *AShareService) AuctionShortTermBenchmark(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareAuctionShortTermBenchmark, params)
}

// SpecialDataSkyrocketList calls GET /api/a-share/special-data/skyrocket-list.
func (s *AShareService) SpecialDataSkyrocketList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataSkyrocketList, params)
}

// SpecialDataHotStockList calls GET /api/a-share/special-data/hot-stock-list.
func (s *AShareService) SpecialDataHotStockList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataHotStockList, params)
}

// SpecialDataHotStockListHistory calls GET /api/a-share/special-data/hot-stock-list-history.
func (s *AShareService) SpecialDataHotStockListHistory(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataHotStockListHistory, params)
}

// SpecialDataHotStockRankTrend calls GET /api/a-share/special-data/hot-stock-rank-trend.
func (s *AShareService) SpecialDataHotStockRankTrend(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataHotStockRankTrend, params)
}

// SpecialDataLimitUpPool calls GET /api/a-share/special-data/limit-up-pool.
func (s *AShareService) SpecialDataLimitUpPool(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataLimitUpPool, params)
}

// SpecialDataLimitDownPool calls GET /api/a-share/special-data/limit-down-pool.
func (s *AShareService) SpecialDataLimitDownPool(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataLimitDownPool, params)
}

// SpecialDataLimitBreakPool calls GET /api/a-share/special-data/limit-break-pool.
func (s *AShareService) SpecialDataLimitBreakPool(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataLimitBreakPool, params)
}

// SpecialDataLimitUpLadder calls GET /api/a-share/special-data/limit-up-ladder.
func (s *AShareService) SpecialDataLimitUpLadder(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataLimitUpLadder, params)
}

// SpecialDataDragonTigerDepartmentClassicRecord calls GET /api/a-share/special-data/dragon-tiger-department-classic-record.
func (s *AShareService) SpecialDataDragonTigerDepartmentClassicRecord(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataDragonTigerDepartmentClassicRecord, params)
}

// SpecialDataDragonTigerDepartmentHistory calls GET /api/a-share/special-data/dragon-tiger-department-history.
func (s *AShareService) SpecialDataDragonTigerDepartmentHistory(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataDragonTigerDepartmentHistory, params)
}

// SpecialDataAuctionStockOpportunities calls GET /api/a-share/special-data/auction-stock-opportunities.
func (s *AShareService) SpecialDataAuctionStockOpportunities(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataAuctionStockOpportunities, params)
}

// SpecialDataAuctionOpportunityDates calls GET /api/a-share/special-data/auction-opportunity-dates.
func (s *AShareService) SpecialDataAuctionOpportunityDates(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareSpecialDataAuctionOpportunityDates, params)
}

// ValuationsSnapshot calls GET /api/a-share/valuations/snapshot.
func (s *AShareService) ValuationsSnapshot(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareValuationsSnapshot, params)
}

// CorporateActionsAdjustmentFactors calls GET /api/a-share/corporate-actions/adjustment-factors.
func (s *AShareService) CorporateActionsAdjustmentFactors(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointAShareCorporateActionsAdjustmentFactors, params)
}

// CatalogThsIndexList calls GET /api/a-share-index/catalog/ths-index-list.
func (s *IndexService) CatalogThsIndexList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointIndexCatalogThsIndexList, params)
}

// ConstituentsThsStockList calls GET /api/a-share-index/constituents/ths-stock-list.
func (s *IndexService) ConstituentsThsStockList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointIndexConstituentsThsStockList, params)
}

// PricesSnapshot calls GET /api/a-share-index/prices/snapshot.
func (s *IndexService) PricesSnapshot(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointIndexPricesSnapshot, params)
}

// PricesHistorical calls GET /api/a-share-index/prices/historical.
func (s *IndexService) PricesHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointIndexPricesHistorical, params)
}

// PricesHistoricalBatch calls GET /api/a-share-index/prices/historical-batch.
func (s *IndexService) PricesHistoricalBatch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointIndexPricesHistoricalBatch, params)
}

// IPOApplicationList calls GET /api/hk-share/ipo/application-list.
func (s *HKShareService) IPOApplicationList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointHKShareIPOApplicationList, params)
}

// IPOCalendarList calls GET /api/hk-share/ipo/calendar-list.
func (s *HKShareService) IPOCalendarList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointHKShareIPOCalendarList, params)
}

// IPOIssueDetail calls GET /api/hk-share/ipo/issue-detail.
func (s *HKShareService) IPOIssueDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointHKShareIPOIssueDetail, params)
}

// CompaniesDetail calls GET /api/fund/companies/detail.
func (s *FundService) CompaniesDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundCompaniesDetail, params)
}

// ProfileDetail calls GET /api/fund/profile/detail.
func (s *FundService) ProfileDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundProfileDetail, params)
}

// MarketSnapshot calls GET /api/fund/market/snapshot.
func (s *FundService) MarketSnapshot(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundMarketSnapshot, params)
}

// MarketHistorical calls GET /api/fund/market/historical.
func (s *FundService) MarketHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundMarketHistorical, params)
}

// MarketHistoricalBatch calls GET /api/fund/market/historical-batch.
func (s *FundService) MarketHistoricalBatch(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundMarketHistoricalBatch, params)
}

// FinancialsIndicators calls GET /api/fund/financials/indicators.
func (s *FundService) FinancialsIndicators(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundFinancialsIndicators, params)
}

// FinancialsIncomeStatements calls GET /api/fund/financials/income-statements.
func (s *FundService) FinancialsIncomeStatements(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundFinancialsIncomeStatements, params)
}

// FinancialsBalanceSheets calls GET /api/fund/financials/balance-sheets.
func (s *FundService) FinancialsBalanceSheets(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundFinancialsBalanceSheets, params)
}

// PerformanceNAV calls GET /api/fund/performance/nav.
func (s *FundService) PerformanceNAV(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPerformanceNAV, params)
}

// PerformanceNAVSnapshot calls GET /api/fund/performance/nav-snapshot.
func (s *FundService) PerformanceNAVSnapshot(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPerformanceNAVSnapshot, params)
}

// PerformanceNAVVolatility calls GET /api/fund/performance/nav-volatility.
func (s *FundService) PerformanceNAVVolatility(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPerformanceNAVVolatility, params)
}

// PerformanceReturns calls GET /api/fund/performance/returns.
func (s *FundService) PerformanceReturns(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPerformanceReturns, params)
}

// PerformanceIndicatorsHistorical calls GET /api/fund/performance/indicators-historical.
func (s *FundService) PerformanceIndicatorsHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPerformanceIndicatorsHistorical, params)
}

// PerformanceDrawdowns calls GET /api/fund/performance/drawdowns.
func (s *FundService) PerformanceDrawdowns(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPerformanceDrawdowns, params)
}

// PortfolioHoldings calls GET /api/fund/portfolio/holdings.
func (s *FundService) PortfolioHoldings(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioHoldings, params)
}

// PortfolioStockHistory calls GET /api/fund/portfolio/stock-history.
func (s *FundService) PortfolioStockHistory(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioStockHistory, params)
}

// PortfolioBondHistory calls GET /api/fund/portfolio/bond-history.
func (s *FundService) PortfolioBondHistory(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioBondHistory, params)
}

// PortfolioStockReportDates calls GET /api/fund/portfolio/stock-report-dates.
func (s *FundService) PortfolioStockReportDates(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioStockReportDates, params)
}

// PortfolioBondReportDates calls GET /api/fund/portfolio/bond-report-dates.
func (s *FundService) PortfolioBondReportDates(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioBondReportDates, params)
}

// PortfolioAssetAllocation calls GET /api/fund/portfolio/asset-allocation.
func (s *FundService) PortfolioAssetAllocation(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioAssetAllocation, params)
}

// PortfolioIndustryAllocation calls GET /api/fund/portfolio/industry-allocation.
func (s *FundService) PortfolioIndustryAllocation(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundPortfolioIndustryAllocation, params)
}

// HoldersDetail calls GET /api/fund/holders/detail.
func (s *FundService) HoldersDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundHoldersDetail, params)
}

// HoldersTop calls GET /api/fund/holders/top.
func (s *FundService) HoldersTop(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundHoldersTop, params)
}

// ManagersInvestmentStyle calls GET /api/fund/managers/investment-style.
func (s *FundService) ManagersInvestmentStyle(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundManagersInvestmentStyle, params)
}

// ManagersPerformance calls GET /api/fund/managers/performance.
func (s *FundService) ManagersPerformance(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundManagersPerformance, params)
}

// ManagersExperience calls GET /api/fund/managers/experience.
func (s *FundService) ManagersExperience(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundManagersExperience, params)
}

// ManagersDetail calls GET /api/fund/managers/detail.
func (s *FundService) ManagersDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundManagersDetail, params)
}

// BacktestResult calls GET /api/fund/backtest/result.
func (s *FundService) BacktestResult(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundBacktestResult, params)
}

// BacktestIndicators calls GET /api/fund/backtest/indicators.
func (s *FundService) BacktestIndicators(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundBacktestIndicators, params)
}

// QuotaSummary calls GET /api/fund/quota/summary.
func (s *FundService) QuotaSummary(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundQuotaSummary, params)
}

// QuotaList calls GET /api/fund/quota/list.
func (s *FundService) QuotaList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundQuotaList, params)
}

// NewsArticleList calls GET /api/fund/news/article-list.
func (s *FundService) NewsArticleList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundNewsArticleList, params)
}

// OfferingsList calls GET /api/fund/offerings/list.
func (s *FundService) OfferingsList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundOfferingsList, params)
}

// DiagnosticsDetail calls GET /api/fund/diagnostics/detail.
func (s *FundService) DiagnosticsDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundDiagnosticsDetail, params)
}

// CorporateActionsDividends calls GET /api/fund/corporate-actions/dividends.
func (s *FundService) CorporateActionsDividends(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFundCorporateActionsDividends, params)
}

// CalendarTradingSchedule calls GET /api/futures/calendar/trading-schedule.
func (s *FuturesService) CalendarTradingSchedule(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesCalendarTradingSchedule, params)
}

// CalendarSessionTimeline calls GET /api/futures/calendar/session-timeline.
func (s *FuturesService) CalendarSessionTimeline(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesCalendarSessionTimeline, params)
}

// VarietiesList calls GET /api/futures/varieties/list.
func (s *FuturesService) VarietiesList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesVarietiesList, params)
}

// VarietyPlatesList calls GET /api/futures/variety-plates/list.
func (s *FuturesService) VarietyPlatesList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesVarietyPlatesList, params)
}

// ContractsDetail calls GET /api/futures/contracts/detail.
func (s *FuturesService) ContractsDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesContractsDetail, params)
}

// ContractsList calls GET /api/futures/contracts/list.
func (s *FuturesService) ContractsList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesContractsList, params)
}

// PricesIntraday calls GET /api/futures/prices/intraday.
func (s *FuturesService) PricesIntraday(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPricesIntraday, params)
}

// PricesDaily calls GET /api/futures/prices/daily.
func (s *FuturesService) PricesDaily(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPricesDaily, params)
}

// PositionsVarietyDaily calls GET /api/futures/positions/variety-daily.
func (s *FuturesService) PositionsVarietyDaily(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPositionsVarietyDaily, params)
}

// PositionsCompanyVarietyDaily calls GET /api/futures/positions/company-variety-daily.
func (s *FuturesService) PositionsCompanyVarietyDaily(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPositionsCompanyVarietyDaily, params)
}

// PositionsContractDaily calls GET /api/futures/positions/contract-daily.
func (s *FuturesService) PositionsContractDaily(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPositionsContractDaily, params)
}

// PositionsContractHistorical calls GET /api/futures/positions/contract-historical.
func (s *FuturesService) PositionsContractHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPositionsContractHistorical, params)
}

// PositionsCompanyList calls GET /api/futures/positions/company-list.
func (s *FuturesService) PositionsCompanyList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesPositionsCompanyList, params)
}

// BasisMainContinuousLatest calls GET /api/futures/basis/main-continuous-latest.
func (s *FuturesService) BasisMainContinuousLatest(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesBasisMainContinuousLatest, params)
}

// BasisHistorical calls GET /api/futures/basis/historical.
func (s *FuturesService) BasisHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesBasisHistorical, params)
}

// WarehouseReceiptsHistorical calls GET /api/futures/warehouse-receipts/historical.
func (s *FuturesService) WarehouseReceiptsHistorical(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesWarehouseReceiptsHistorical, params)
}

// ContractsMainContinuousList calls GET /api/futures/contracts/main-continuous-list.
func (s *FuturesService) ContractsMainContinuousList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesContractsMainContinuousList, params)
}

// ContractsMainList calls GET /api/futures/contracts/main-list.
func (s *FuturesService) ContractsMainList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesContractsMainList, params)
}

// ContractsSecondaryMainList calls GET /api/futures/contracts/secondary-main-list.
func (s *FuturesService) ContractsSecondaryMainList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesContractsSecondaryMainList, params)
}

// ContractsCommodityIndexList calls GET /api/futures/contracts/commodity-index-list.
func (s *FuturesService) ContractsCommodityIndexList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointFuturesContractsCommodityIndexList, params)
}

// CalendarSessionTimeline calls GET /api/options/calendar/session-timeline.
func (s *OptionsService) CalendarSessionTimeline(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointOptionsCalendarSessionTimeline, params)
}

// VarietiesList calls GET /api/options/varieties/list.
func (s *OptionsService) VarietiesList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointOptionsVarietiesList, params)
}

// ContractsDetail calls GET /api/options/contracts/detail.
func (s *OptionsService) ContractsDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointOptionsContractsDetail, params)
}

// ContractsList calls GET /api/options/contracts/list.
func (s *OptionsService) ContractsList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointOptionsContractsList, params)
}

// PricesIntraday calls GET /api/options/prices/intraday.
func (s *OptionsService) PricesIntraday(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointOptionsPricesIntraday, params)
}

// PricesDaily calls GET /api/options/prices/daily.
func (s *OptionsService) PricesDaily(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointOptionsPricesDaily, params)
}

// ArticleDetail calls GET /api/news/article/detail.
func (s *NewsService) ArticleDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsArticleDetail, params)
}

// TopicHotList calls GET /api/news/topic/hot-list.
func (s *NewsService) TopicHotList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsTopicHotList, params)
}

// AnomalyAnalysis calls GET /api/news/anomaly/analysis.
func (s *NewsService) AnomalyAnalysis(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsAnomalyAnalysis, params)
}

// StockTimelineList calls GET /api/news/stock/timeline-list.
func (s *NewsService) StockTimelineList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsStockTimelineList, params)
}

// FlashList calls GET /api/news/flash/list.
func (s *NewsService) FlashList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsFlashList, params)
}

// FlashRefresh calls GET /api/news/flash/refresh.
func (s *NewsService) FlashRefresh(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsFlashRefresh, params)
}

// NoticeList calls GET /api/news/notice/list.
func (s *NewsService) NoticeList(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsNoticeList, params)
}

// NoticeDetail calls GET /api/news/notice/detail.
func (s *NewsService) NoticeDetail(ctx context.Context, params Params) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointNewsNoticeDetail, params)
}

// DailyKDownloadURL calls GET /api/dump/market-dumps/daily-k/download-url.
func (s *DumpsService) DailyKDownloadURL(ctx context.Context) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointDumpsDailyKDownloadURL, nil)
}

// DailyK10DDownloadURL calls GET /api/dump/market-dumps/daily-k-10d/download-url.
func (s *DumpsService) DailyK10DDownloadURL(ctx context.Context) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointDumpsDailyK10DDownloadURL, nil)
}

// AdjustmentFactorsDownloadURL calls GET /api/dump/market-dumps/adjustment-factors/download-url.
func (s *DumpsService) AdjustmentFactorsDownloadURL(ctx context.Context) (*APIResponse, error) {
	return s.client.Get(ctx, EndpointDumpsAdjustmentFactorsDownloadURL, nil)
}
