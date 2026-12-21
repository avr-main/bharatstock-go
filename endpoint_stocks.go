package bharatstock

// StocksService groups stock profile, quote, price, financial, ratio, technical, corporate-action,
// shareholding, comparison and mutual-fund holding endpoints.
// A zero-value StocksService is not usable.
// Access StocksService through [Client.Stocks].
// StocksService is safe for concurrent use by multiple goroutines.
type StocksService struct {
	client *Client
}

// getClient returns the underlying [*Client] or nil when ss is nil.
func (ss *StocksService) getClient() *Client {
	if ss == nil {
		return nil
	}
	return ss.client
}

// StockSummary represents core listing metadata for one stock from GET /v1/search and GET /v1/stocks.
// MarketCap is in INR (not INR crores).
type StockSummary struct {
	Symbol          string        `json:"symbol"`            // exchange ticker symbol
	ISIN            string        `json:"isin"`              // International Securities Identification Number
	CompanyName     string        `json:"company_name"`      // registered company name
	Sector          *string       `json:"sector"`            // sector classification or nil when unavailable
	Exchange        string        `json:"exchange"`          // listing exchange ("NSE" or "BSE")
	IsActive        bool          `json:"is_active"`         // true when the listing is active
	LastTradingDate *string       `json:"last_trading_date"` // last trading session date for a delisted company (YYYY-MM-DD) or nil for listed
	DelistingDate   *string       `json:"delisting_date"`    // formal exchange delisting date (YYYY-MM-DD), or nil when unavailable or listed
	MarketCap       *float64      `json:"market_cap"`        // market capitalization in INR or nil when unavailable
	MarketCapRank   *int          `json:"market_cap_rank"`   // market capitalization rank or nil when unavailable
	DataCoverage    *DataCoverage `json:"data_coverage"`     // structural data availability flags or nil when omitted
}

// DataCoverage represents structural dataset coverage flags embedded in [StockSummary] and [StockDetail].
// A true flag shows that the dataset is supported for the stock, not that each field is non-nil.
type DataCoverage struct {
	FinancialsQuarterlyCurrent        bool `json:"financials_quarterly_current"`         // current quarterly financials are supported
	FinancialsAnnual                  bool `json:"financials_annual"`                    // annual financials are supported
	FinancialsQuarterlyHistoricalOnly bool `json:"financials_quarterly_historical_only"` // only historical quarterly financials are supported
	SectorIndustry                    bool `json:"sector_industry"`                      // sector and industry metadata are supported
	DailyPrices                       bool `json:"daily_prices"`                         // historical daily EOD prices are supported
	CorporateActions                  bool `json:"corporate_actions"`                    // corporate action history is supported
}

// StockDetail represents the full company profile from GET /v1/stocks/{ticker}.
// MarketCap is in INR (not INR crores).
type StockDetail struct {
	Symbol            string             `json:"symbol"`              // exchange ticker symbol
	ISIN              string             `json:"isin"`                // International Securities Identification Number
	CompanyName       string             `json:"company_name"`        // registered company name
	Sector            *string            `json:"sector"`              // sector classification or nil when unavailable
	Exchange          string             `json:"exchange"`            // listing exchange ("NSE" or "BSE")
	IsActive          bool               `json:"is_active"`           // true when the listing is active
	LastTradingDate   *string            `json:"last_trading_date"`   // last trading session date for a delisted company (YYYY-MM-DD) or nil for listed
	DelistingDate     *string            `json:"delisting_date"`      // formal exchange delisting date (YYYY-MM-DD), or nil when unavailable or listed
	MarketCap         *float64           `json:"market_cap"`          // market capitalization in INR or nil when unavailable
	MarketCapRank     *int               `json:"market_cap_rank"`     // market capitalization rank or nil when unavailable
	DataCoverage      *DataCoverage      `json:"data_coverage"`       // structural data availability flags or nil when omitted
	Industry          *string            `json:"industry"`            // industry classification or nil when unavailable
	ListingDate       *string            `json:"listing_date"`        // exchange listing date (YYYY-MM-DD) or nil when unavailable
	FaceValue         *float64           `json:"face_value"`          // share face value in INR or nil when unavailable
	LatestPrice       *PriceSnapshot     `json:"latest_price"`        // latest end-of-day price summary or nil when unavailable
	Metrics           *MetricsSnapshot   `json:"metrics"`             // pre-computed daily metrics snapshot or nil when unavailable
	MFHoldingsSummary *MFHoldingsSummary `json:"mf_holdings_summary"` // mutual fund ownership summary or nil when unavailable
}

// PriceSnapshot represents the latest end-of-day price summary embedded in [StockDetail].
type PriceSnapshot struct {
	TradeDate   string   `json:"trade_date"`   // trading session date (YYYY-MM-DD)
	Open        *float64 `json:"open"`         // opening price in INR
	High        *float64 `json:"high"`         // intraday high price in INR
	Low         *float64 `json:"low"`          // intraday low price in INR
	Close       *float64 `json:"close"`        // closing price in INR
	PrevClose   *float64 `json:"prev_close"`   // previous session closing price in INR
	Volume      *int64   `json:"volume"`       // traded volume in shares
	DeliveryPct *float64 `json:"delivery_pct"` // deliverable quantity percentage
}

// MetricsSnapshot holds pre-computed daily price, return, valuation, profitability, balance-sheet,
// cash-flow and shareholding metrics embedded in [StockDetail].
//
// Pointer fields are nil when a metric or metadata value is absent or not computable.
// When PriceStale is true, PERatio, EarningsYield and PEGRatio are nil.
// MarketCap is in INR crores, AvgTurnover30D is in INR lakhs and all other rupee amounts are in INR.
type MetricsSnapshot struct {
	Price                  *float64 `json:"price"`                      // latest closing price in INR
	High52W                *float64 `json:"high_52w"`                   // 52-week high price in INR
	Low52W                 *float64 `json:"low_52w"`                    // 52-week low price in INR
	DistanceFrom52WHighPct *float64 `json:"distance_from_52w_high_pct"` // percentage distance from 52-week high
	DistanceFrom52WLowPct  *float64 `json:"distance_from_52w_low_pct"`  // percentage distance from 52-week low
	AvgVolume30D           *float64 `json:"avg_volume_30d"`             // 30-calendar-day trailing mean daily volume in shares
	AvgDeliveryPct30D      *float64 `json:"avg_delivery_pct_30d"`       // 30-calendar-day trailing mean delivery percentage
	AvgTurnover30D         *float64 `json:"avg_turnover_30d"`           // 30-calendar-day trailing mean daily turnover in INR lakhs
	PriceVs200DMAPct       *float64 `json:"price_vs_200dma_pct"`        // percentage difference from 200-day moving average
	PriceVs50DMAPct        *float64 `json:"price_vs_50dma_pct"`         // percentage difference from 50-day moving average

	Return1W       *float64 `json:"return_1w"`       // 1-week price return
	Return1M       *float64 `json:"return_1m"`       // 1-month price return
	Return3M       *float64 `json:"return_3m"`       // 3-month price return
	Return6M       *float64 `json:"return_6m"`       // 6-month price return
	Return1Y       *float64 `json:"return_1y"`       // 1-year price return
	Return2Y       *float64 `json:"return_2y"`       // 2-year price return
	Return3Y       *float64 `json:"return_3y"`       // 3-year price return
	Return5Y       *float64 `json:"return_5y"`       // 5-year price return
	Volatility30D  *float64 `json:"volatility_30d"`  // 30-day price volatility
	Volatility365D *float64 `json:"volatility_365d"` // 365-day price volatility

	MarketCap         *float64 `json:"market_cap"`           // market capitalization in INR crores
	PERatio           *float64 `json:"pe_ratio"`             // price-to-earnings ratio, nil when PriceStale is true
	PBRatio           *float64 `json:"pb_ratio"`             // price-to-book ratio
	BookValuePerShare *float64 `json:"book_value_per_share"` // book value per share in INR
	ROE               *float64 `json:"roe"`                  // return on equity
	ROCE              *float64 `json:"roce"`                 // return on capital employed
	DividendYield     *float64 `json:"dividend_yield"`       // trailing dividend yield
	EarningsYield     *float64 `json:"earnings_yield"`       // earnings yield, nil when PriceStale is true
	PEGRatio          *float64 `json:"peg_ratio"`            // price/earnings-to-growth ratio, nil when PriceStale is true
	EVToEBITDA        *float64 `json:"ev_to_ebitda"`         // enterprise value to EBITDA ratio
	EnterpriseValue   *float64 `json:"enterprise_value"`     // enterprise value in INR
	PriceToSales      *float64 `json:"price_to_sales"`       // price-to-sales ratio
	EPS               *float64 `json:"eps"`                  // basic earnings per share in INR
	DilutedEPS        *float64 `json:"diluted_eps"`          // diluted earnings per share in INR
	CashPerShare      *float64 `json:"cash_per_share"`       // cash per share in INR
	RevenuePerShare   *float64 `json:"revenue_per_share"`    // revenue per share in INR

	OperatingMargin          *float64 `json:"operating_margin"`             // operating profit margin
	NetMargin                *float64 `json:"net_margin"`                   // net profit margin
	EBITDAMargin             *float64 `json:"ebitda_margin"`                // EBITDA margin
	EBITDA                   *float64 `json:"ebitda"`                       // earnings before interest, taxes, depreciation and amortization in INR
	RevenueTTM               *float64 `json:"revenue_ttm"`                  // trailing 12-month revenue in INR
	NetProfitTTM             *float64 `json:"net_profit_ttm"`               // trailing 12-month net profit in INR
	RevenueGrowthYoY         *float64 `json:"revenue_growth_yoy"`           // year-over-year revenue growth
	ProfitGrowthYoY          *float64 `json:"profit_growth_yoy"`            // year-over-year net profit growth
	EPSGrowthYoY             *float64 `json:"eps_growth_yoy"`               // year-over-year EPS growth
	RevenueGrowthQoQ         *float64 `json:"revenue_growth_qoq"`           // quarter-over-quarter revenue growth
	NetProfitMarginQoQChange *float64 `json:"net_profit_margin_qoq_change"` // quarter-over-quarter change in net profit margin

	DebtToEquity      *float64 `json:"debt_to_equity"`     // debt-to-equity ratio
	CurrentRatio      *float64 `json:"current_ratio"`      // current assets to current liabilities ratio
	InterestCoverage  *float64 `json:"interest_coverage"`  // interest coverage ratio
	TotalDebt         *float64 `json:"total_debt"`         // total debt in INR
	WorkingCapital    *float64 `json:"working_capital"`    // working capital in INR
	AssetTurnover     *float64 `json:"asset_turnover"`     // asset turnover ratio
	InventoryTurnover *float64 `json:"inventory_turnover"` // inventory turnover ratio
	ReceivablesDays   *float64 `json:"receivables_days"`   // receivable days
	PayablesDays      *float64 `json:"payables_days"`      // payable days

	CashFlowOperating     *float64 `json:"cash_flow_operating"`     // operating cash flow in INR
	FreeCashFlow          *float64 `json:"free_cash_flow"`          // free cash flow in INR
	CFOToNetProfit        *float64 `json:"cfo_to_net_profit"`       // operating cash flow to net profit ratio
	TaxRate               *float64 `json:"tax_rate"`                // effective tax rate
	DepreciationToRevenue *float64 `json:"depreciation_to_revenue"` // depreciation to revenue ratio

	PromoterHolding             *float64 `json:"promoter_holding"`                // promoter shareholding
	PromoterHoldingChangeQoQ    *float64 `json:"promoter_holding_change_qoq"`     // quarter-over-quarter change in promoter holding
	FIIHolding                  *float64 `json:"fii_holding"`                     // foreign institutional investor holding
	DIIHolding                  *float64 `json:"dii_holding"`                     // domestic institutional investor holding
	MutualFundsHolding          *float64 `json:"mutual_funds_holding"`            // mutual fund shareholding
	PublicHolding               *float64 `json:"public_holding"`                  // public shareholding
	IndividualsHolding          *float64 `json:"individuals_holding"`             // individual investor shareholding
	FIIHoldingChangeQoQ         *float64 `json:"fii_holding_change_qoq"`          // quarter-over-quarter change in FII holding
	DIIHoldingChangeQoQ         *float64 `json:"dii_holding_change_qoq"`          // quarter-over-quarter change in DII holding
	MutualFundsHoldingChangeQoQ *float64 `json:"mutual_funds_holding_change_qoq"` // quarter-over-quarter change in mutual fund holding
	TotalShares                 *float64 `json:"total_shares"`                    // total shares from shareholding filings
	SharesOutstanding           *float64 `json:"shares_outstanding"`              // total outstanding shares

	ComputedAt    *string `json:"computed_at"`     // timestamp when metrics were computed
	LastTradeDate *string `json:"last_trade_date"` // latest trade date used for price metrics (YYYY-MM-DD)
	PriceStale    *bool   `json:"price_stale"`     // true when latest price data is stale
}

// MFHoldingsSummary summarizes mutual fund ownership embedded in [StockDetail].
type MFHoldingsSummary struct {
	PortfolioDate   *string         `json:"portfolio_date"`    // monthly portfolio disclosure date (YYYY-MM-DD) or nil when unavailable
	TotalSchemes    int             `json:"total_schemes"`     // number of mutual fund schemes holding the stock
	TotalFundHouses int             `json:"total_fund_houses"` // number of asset management companies holding the stock
	TotalValueCr    *float64        `json:"total_value_cr"`    // combined holding market value in INR crores
	TopHolders      []MFHoldingItem `json:"top_holders"`       // largest mutual fund scheme holdings
}

// MFHoldingItem represents one mutual fund scheme position in a stock from GET /v1/stocks/{ticker}/mf-holdings.
// [MFHoldingsSummary] also embeds MFHoldingItem entries in TopHolders.
type MFHoldingItem struct {
	PortfolioDate  string   `json:"portfolio_date"`  // monthly portfolio disclosure date (YYYY-MM-DD)
	FundHouse      string   `json:"fund_house"`      // asset management company name
	SchemeName     string   `json:"scheme_name"`     // mutual fund scheme name
	Quantity       *float64 `json:"quantity"`        // shares held by the scheme
	MarketValueCr  *float64 `json:"market_value_cr"` // holding market value in INR crores
	PctOfAUM       *float64 `json:"pct_of_aum"`      // share of scheme assets under management in percent
	QuantityChange *int64   `json:"quantity_change"` // month-over-month share quantity change
}

// QuoteItem represents one ticker quote snapshot from GET /v1/stocks/quotes.
// When Found is false, price and metadata pointer fields are nil.
type QuoteItem struct {
	Symbol      string   `json:"symbol"`       // requested exchange ticker symbol
	CompanyName *string  `json:"company_name"` // registered company name or nil when not found
	TradeDate   *string  `json:"trade_date"`   // latest trading session date (YYYY-MM-DD)
	Open        *float64 `json:"open"`         // opening price in INR
	High        *float64 `json:"high"`         // intraday high price in INR
	Low         *float64 `json:"low"`          // intraday low price in INR
	Close       *float64 `json:"close"`        // closing price in INR
	PrevClose   *float64 `json:"prev_close"`   // previous session closing price in INR
	ChangePct   *float64 `json:"change_pct"`   // daily closing price change percentage
	Volume      *int64   `json:"volume"`       // traded volume in shares
	PriceStale  *bool    `json:"price_stale"`  // true when latest price data is stale
	Found       bool     `json:"found"`        // true when the symbol exists in the API
}

// ComparisonItem represents one stock row in a peer comparison from GET /v1/stocks/compare.
// Stocks without a computed metrics snapshot include nil ratio fields.
// MarketCap is in INR (not INR crores).
type ComparisonItem struct {
	Symbol      string   `json:"symbol"`       // exchange ticker symbol
	CompanyName string   `json:"company_name"` // registered company name
	Sector      *string  `json:"sector"`       // sector classification or nil when unavailable
	Price       *float64 `json:"price"`        // latest closing price in INR
	MarketCap   *float64 `json:"market_cap"`   // market capitalization in INR
	PERatio     *float64 `json:"pe_ratio"`     // price-to-earnings ratio
	PBRatio     *float64 `json:"pb_ratio"`     // price-to-book ratio
	ROE         *float64 `json:"roe"`          // return on equity
	ROCE        *float64 `json:"roce"`         // return on capital employed
	EPS         *float64 `json:"eps"`          // basic earnings per share in INR
}

// ShareholdingPatternItem represents one quarter shareholding breakdown from GET /v1/stocks/{ticker}/shareholding.
// Data originates from NSE shareholding-pattern corporate filings.
type ShareholdingPatternItem struct {
	AsOnDate              string   `json:"as_on_date"`              // quarter-end filing date (YYYY-MM-DD)
	PromoterPct           *float64 `json:"promoter_pct"`            // promoter shareholding percentage
	PublicPct             *float64 `json:"public_pct"`              // public shareholding percentage
	EmployeeTrustPct      *float64 `json:"employee_trust_pct"`      // employee benefit trust shareholding percentage
	FIIPct                *float64 `json:"fii_pct"`                 // foreign institutional investor shareholding percentage
	DIIPct                *float64 `json:"dii_pct"`                 // domestic institutional investor shareholding percentage
	MutualFundsPct        *float64 `json:"mutual_funds_pct"`        // mutual fund shareholding percentage
	IndividualsPct        *float64 `json:"individuals_pct"`         // individual investor shareholding percentage
	TotalShares           *float64 `json:"total_shares"`            // total equity shares reported in the filing
	PromoterPledgedPct    *float64 `json:"promoter_pledged_pct"`    // shares pledged as a percentage of promoter holding
	PromoterEncumberedPct *float64 `json:"promoter_encumbered_pct"` // shares encumbered as a percentage of promoter holding
}

// DailyPricePoint represents one trading session of historical EOD OHLCV, delivery
// and corporate-action-adjusted prices from GET /v1/stocks/{ticker}/prices.
type DailyPricePoint struct {
	TradeDate        string   `json:"trade_date"`        // trading session date (YYYY-MM-DD)
	Open             *float64 `json:"open"`              // opening price in INR
	High             *float64 `json:"high"`              // intraday high price in INR
	Low              *float64 `json:"low"`               // intraday low price in INR
	Close            *float64 `json:"close"`             // closing price in INR
	PrevClose        *float64 `json:"prev_close"`        // previous session closing price in INR
	Volume           *int64   `json:"volume"`            // traded volume in shares
	TurnoverLakhs    *float64 `json:"turnover_lakhs"`    // traded turnover in INR lakhs
	NumTrades        *int64   `json:"num_trades"`        // number of executed trades
	DeliveryQty      *int64   `json:"delivery_qty"`      // deliverable share quantity
	DeliveryPct      *float64 `json:"delivery_pct"`      // deliverable quantity percentage
	AdjustedClose    *float64 `json:"adjusted_close"`    // split- and bonus-adjusted closing price in INR
	AdjustmentFactor *float64 `json:"adjustment_factor"` // cumulative corporate-action adjustment factor
}

// FinancialPeriod represents one quarterly or annual financial statement from GET /v1/stocks/{ticker}/financials.
//
// Pointer fields are nil when a disclosure is absent or does not apply to StatementFormat.
// Balance-sheet fields populate on annual rows and on half-year quarterly dates (30 September and 31 March).
// Cash-flow fields populate only on annual rows and are nil on quarterly rows.
// For general insurers, TotalAssets, TotalEquity, EquityAttributableToOwners,
// MinorityInterestBalance, CurrentAssets, and CurrentLiabilities are nil.
type FinancialPeriod struct {
	PeriodType    string  `json:"period_type"`     // reporting period type ("quarterly" or "annual")
	FiscalYear    string  `json:"fiscal_year"`     // fiscal year label
	Quarter       *string `json:"quarter"`         // fiscal quarter label or nil for annual rows
	PeriodLabel   *string `json:"period_label"`    // display label ("Q1"-"Q4", "H1"-"H2", or nil for annual periods)
	PeriodEndDate string  `json:"period_end_date"` // reporting period end date (YYYY-MM-DD)

	Revenue                                           *float64 `json:"revenue"`                                                // revenue from operations in INR
	OtherIncome                                       *float64 `json:"other_income"`                                           // other income in INR
	TotalIncome                                       *float64 `json:"total_income"`                                           // total income in INR
	CostOfMaterialsConsumed                           *float64 `json:"cost_of_materials_consumed"`                             // cost of materials consumed in INR
	PurchasesOfStockInTrade                           *float64 `json:"purchases_of_stock_in_trade"`                            // purchases of stock-in-trade in INR
	EmployeeBenefitExpense                            *float64 `json:"employee_benefit_expense"`                               // employee benefit expense in INR
	FinanceCosts                                      *float64 `json:"finance_costs"`                                          // finance costs in INR
	DepreciationAndAmortisation                       *float64 `json:"depreciation_and_amortisation"`                          // depreciation and amortization expense in INR
	OtherExpenses                                     *float64 `json:"other_expenses"`                                         // other operating expenses in INR
	TotalExpenses                                     *float64 `json:"total_expenses"`                                         // total expenses in INR
	OperatingProfit                                   *float64 `json:"operating_profit"`                                       // operating profit in INR
	EBITDA                                            *float64 `json:"ebitda"`                                                 // earnings before interest, taxes, depreciation and amortization in INR
	ExceptionalItems                                  *float64 `json:"exceptional_items"`                                      // exceptional items in INR
	ProfitBeforeTax                                   *float64 `json:"profit_before_tax"`                                      // profit before tax in INR
	CurrentTax                                        *float64 `json:"current_tax"`                                            // current tax expense in INR
	DeferredTax                                       *float64 `json:"deferred_tax"`                                           // deferred tax expense in INR
	TaxExpense                                        *float64 `json:"tax_expense"`                                            // total tax expense in INR
	ProfitFromContinuingOperations                    *float64 `json:"profit_from_continuing_operations"`                      // profit from continuing operations in INR
	ShareOfProfitAssociates                           *float64 `json:"share_of_profit_associates"`                             // as-filed share of profit or loss from associates and joint ventures in INR
	ProfitFromDiscontinuedOperations                  *float64 `json:"profit_from_discontinued_operations"`                    // as-filed profit or loss from discontinued operations in INR
	NetProfit                                         *float64 `json:"net_profit"`                                             // net profit for the period in INR
	NetProfitAttributableToOwners                     *float64 `json:"net_profit_attributable_to_owners"`                      // net profit attributable to parent owners in INR
	NetProfitAttributableToOwnersDerived              *bool    `json:"net_profit_attributable_to_owners_derived"`              // true when NetProfitAttributableToOwners was derived
	NetProfitAttributableToMinorityInterest           *float64 `json:"net_profit_attributable_to_minority_interest"`           // net profit attributable to non-controlling interests in INR
	OtherComprehensiveIncome                          *float64 `json:"other_comprehensive_income"`                             // other comprehensive income in INR
	TotalComprehensiveIncome                          *float64 `json:"total_comprehensive_income"`                             // total comprehensive income in INR
	ComprehensiveIncomeAttributableToOwners           *float64 `json:"comprehensive_income_attributable_to_owners"`            // comprehensive income attributable to parent owners in INR
	ComprehensiveIncomeAttributableToMinorityInterest *float64 `json:"comprehensive_income_attributable_to_minority_interest"` // comprehensive income attributable to non-controlling interests in INR
	EPS                                               *float64 `json:"eps"`                                                    // basic earnings per share in INR
	DilutedEPS                                        *float64 `json:"diluted_eps"`                                            // diluted earnings per share in INR
	EPSAdjusted                                       *float64 `json:"eps_adjusted"`                                           // corporate-action-adjusted basic EPS in INR
	DilutedEPSAdjusted                                *float64 `json:"diluted_eps_adjusted"`                                   // corporate-action-adjusted diluted EPS in INR
	EPSAdjustmentFactor                               *float64 `json:"eps_adjustment_factor"`                                  // adjustment factor applied to EPS
	BasisChanged                                      *bool    `json:"basis_changed"`                                          // true when accounting or consolidation basis changed
	EPSContradictsProfit                              *bool    `json:"eps_contradicts_profit"`                                 // true when filed EPS is at least 20x away from net profit per share
	PERatio                                           *float64 `json:"pe_ratio"`                                               // price-to-earnings ratio
	PaidUpEquityCapital                               *float64 `json:"paid_up_equity_capital"`                                 // paid-up equity share capital in INR
	FaceValuePerShare                                 *float64 `json:"face_value_per_share"`                                   // face value per equity share in INR
	DebtEquityRatio                                   *float64 `json:"debt_equity_ratio"`                                      // reported debt-to-equity ratio

	SegmentRevenue      []SegmentBreakdown `json:"segment_revenue"`       // revenue breakdown by business segment
	SegmentResults      []SegmentBreakdown `json:"segment_results"`       // profit breakdown by business segment
	SegmentResultsTotal *float64           `json:"segment_results_total"` // scalar reconciliation total for SegmentResults in INR
	FiledPeriodDays     *int               `json:"filed_period_days"`     // days in source filing when quarterly row is derived from a multi-quarter filing
	ReportedPeriodDays  *int               `json:"reported_period_days"`  // days in reported period for half-yearly filers
	SegmentNotes        *string            `json:"segment_notes"`         // explanatory notes for segment disclosures
	ResultsNotes        *string            `json:"results_notes"`         // explanatory notes for financial results

	TotalAssets                      *float64 `json:"total_assets"`                        // total assets in INR
	NonCurrentAssets                 *float64 `json:"non_current_assets"`                  // total non-current assets in INR
	CurrentAssets                    *float64 `json:"current_assets"`                      // total current assets in INR
	PropertyPlantEquipment           *float64 `json:"property_plant_equipment"`            // property, plant and equipment in INR
	Inventories                      *float64 `json:"inventories"`                         // inventories in INR
	TradeReceivablesCurrent          *float64 `json:"trade_receivables_current"`           // current trade receivables in INR
	CashAndCashEquivalents           *float64 `json:"cash_and_cash_equivalents"`           // cash and cash equivalents in INR
	TotalEquity                      *float64 `json:"total_equity"`                        // total equity in INR
	EquityAttributableToOwners       *float64 `json:"equity_attributable_to_owners"`       // equity attributable to parent owners in INR
	MinorityInterestBalance          *float64 `json:"minority_interest_balance"`           // non-controlling interest balance in INR
	OtherEquity                      *float64 `json:"other_equity"`                        // other equity reserves in INR
	TotalLiabilities                 *float64 `json:"total_liabilities"`                   // total liabilities in INR
	NonCurrentLiabilities            *float64 `json:"non_current_liabilities"`             // total non-current liabilities in INR
	CurrentLiabilities               *float64 `json:"current_liabilities"`                 // total current liabilities in INR
	BorrowingsNonCurrent             *float64 `json:"borrowings_non_current"`              // non-current borrowings in INR
	BorrowingsCurrent                *float64 `json:"borrowings_current"`                  // current borrowings in INR
	TradePayablesCurrent             *float64 `json:"trade_payables_current"`              // current trade payables in INR
	CashFlowOperating                *float64 `json:"cash_flow_operating"`                 // net cash flow from operating activities in INR
	CashFlowInvesting                *float64 `json:"cash_flow_investing"`                 // net cash flow from investing activities in INR
	CashFlowFinancing                *float64 `json:"cash_flow_financing"`                 // net cash flow from financing activities in INR
	NetChangeInCash                  *float64 `json:"net_change_in_cash"`                  // net change in cash and cash equivalents in INR
	Capex                            *float64 `json:"capex"`                               // capital expenditure in INR (free cash flow equals CashFlowOperating minus Capex)
	Goodwill                         *float64 `json:"goodwill"`                            // goodwill in INR
	OtherIntangibleAssets            *float64 `json:"other_intangible_assets"`             // other intangible assets in INR
	CapitalWorkInProgress            *float64 `json:"capital_work_in_progress"`            // capital work-in-progress in INR
	IntangibleAssetsUnderDevelopment *float64 `json:"intangible_assets_under_development"` // intangible assets under development in INR
	InvestmentProperty               *float64 `json:"investment_property"`                 // investment property in INR
	CurrentInvestments               *float64 `json:"current_investments"`                 // current investments in INR
	NonCurrentInvestments            *float64 `json:"noncurrent_investments"`              // non-current investments in INR
	ProvisionsCurrent                *float64 `json:"provisions_current"`                  // current provisions in INR
	ProvisionsNonCurrent             *float64 `json:"provisions_noncurrent"`               // non-current provisions in INR
	DeferredTaxAssetsNet             *float64 `json:"deferred_tax_assets_net"`             // net deferred tax assets in INR
	DeferredTaxLiabilitiesNet        *float64 `json:"deferred_tax_liabilities_net"`        // net deferred tax liabilities in INR
	ChangesInInventories             *float64 `json:"changes_in_inventories"`              // changes in inventories of finished goods and work-in-progress in INR
	LeasePaymentsFinancing           *float64 `json:"lease_payments_financing"`            // principal lease payments in financing cash flow in INR
	LeaseLiabilitiesCurrent          *float64 `json:"lease_liabilities_current"`           // current lease liabilities in INR (balance-sheet periods from March 2026)
	LeaseLiabilitiesNonCurrent       *float64 `json:"lease_liabilities_non_current"`       // non-current lease liabilities in INR (balance-sheet periods from March 2026)
	DebtServiceCoverageRatio         *float64 `json:"debt_service_coverage_ratio"`         // debt service coverage ratio
	InterestServiceCoverageRatio     *float64 `json:"interest_service_coverage_ratio"`     // interest service coverage ratio

	Deposits                    *float64 `json:"deposits"`                       // bank customer deposits in INR
	Advances                    *float64 `json:"advances"`                       // bank loans and advances in INR
	GrossNPA                    *float64 `json:"gross_npa"`                      // gross non-performing assets in INR
	NetNPA                      *float64 `json:"net_npa"`                        // net non-performing assets in INR
	GrossNPAPct                 *float64 `json:"gross_npa_pct"`                  // gross non-performing assets percentage
	NetNPAPct                   *float64 `json:"net_npa_pct"`                    // net non-performing assets percentage
	InterestEarned              *float64 `json:"interest_earned"`                // bank interest earned in INR
	InterestExpended            *float64 `json:"interest_expended"`              // bank interest expended in INR
	CET1Ratio                   *float64 `json:"cet1_ratio"`                     // common equity tier 1 capital ratio
	AdditionalTier1Ratio        *float64 `json:"additional_tier1_ratio"`         // additional tier 1 capital ratio
	Tier1Ratio                  *float64 `json:"tier1_ratio"`                    // tier 1 capital ratio
	ReturnOnAssets              *float64 `json:"return_on_assets"`               // return on assets
	ProvisionsAndContingencies  *float64 `json:"provisions_and_contingencies"`   // provisions and contingencies in INR
	OperatingProfitPreProvision *float64 `json:"operating_profit_pre_provision"` // pre-provision operating profit in INR
	OperatingExpenses           *float64 `json:"operating_expenses"`             // bank operating expenses in INR
	NetInterestIncome           *float64 `json:"net_interest_income"`            // net interest income in INR
	NetInterestMarginPct        *float64 `json:"net_interest_margin_pct"`        // net interest margin percentage
	CreditCostPct               *float64 `json:"credit_cost_pct"`                // credit cost percentage
	CostToIncomePct             *float64 `json:"cost_to_income_pct"`             // cost-to-income ratio percentage
	DepositGrowthYoYPct         *float64 `json:"deposit_growth_yoy_pct"`         // year-over-year deposit growth percentage
	AdvancesGrowthYoYPct        *float64 `json:"advances_growth_yoy_pct"`        // year-over-year advances growth percentage

	GrossPremiumIncome                  *float64 `json:"gross_premium_income"`                    // gross insurance premium income in INR
	NetPremiumIncome                    *float64 `json:"net_premium_income"`                      // net insurance premium income in INR
	InvestmentIncome                    *float64 `json:"investment_income"`                       // insurer investment income in INR
	ClaimsIncurred                      *float64 `json:"claims_incurred"`                         // net insurance claims incurred in INR
	UnderwritingProfit                  *float64 `json:"underwriting_profit"`                     // underwriting profit in INR
	PremiumEarned                       *float64 `json:"premium_earned"`                          // net premium earned in INR
	GrossPremiumWritten                 *float64 `json:"gross_premium_written"`                   // gross premium written in INR
	NetPremiumWritten                   *float64 `json:"net_premium_written"`                     // net premium written in INR
	PolicyholderSurplus                 *float64 `json:"policyholder_surplus"`                    // policyholder fund surplus in INR
	FeesAndCommissionIncome             *float64 `json:"fees_and_commission_income"`              // NBFC fees and commission income in INR
	DividendIncome                      *float64 `json:"dividend_income"`                         // NBFC dividend income in INR
	ImpairmentOnFinancialInstruments    *float64 `json:"impairment_on_financial_instruments"`     // NBFC impairment on financial instruments in INR
	NetCommission                       *float64 `json:"net_commission"`                          // insurer net commission expense in INR
	OperatingExpensesRelatedToInsurance *float64 `json:"operating_expenses_related_to_insurance"` // operating expenses related to insurance business in INR
	PremiumDeficiency                   *float64 `json:"premium_deficiency"`                      // insurer premium deficiency reserve in INR

	ConsolidationType *string `json:"consolidation_type"` // consolidation basis ("consolidated" or "standalone")
	IsAudited         *bool   `json:"is_audited"`         // true when the statement is audited
	StatementFormat   *string `json:"statement_format"`   // filing template ("bank", "nbfc", "insurer" or "commercial")
	FiledDate         *string `json:"filed_date"`         // original exchange release date (YYYY-MM-DD) or nil when unavailable
}

// SegmentBreakdown represents one business segment revenue or result entry in [FinancialPeriod].
type SegmentBreakdown struct {
	Segment string   `json:"segment"` // business segment name
	Value   *float64 `json:"value"`   // segment figure in INR or nil when unavailable
}

// CorporateActionItem represents one corporate action from GET /v1/stocks/{ticker}/corporate-actions.
type CorporateActionItem struct {
	ActionType       string   `json:"action_type"`        // normalized corporate action type (for example, "dividend", "bonus" or "split")
	Subject          string   `json:"subject"`            // raw exchange announcement subject
	ExDate           *string  `json:"ex_date"`            // ex-date (YYYY-MM-DD) or nil when unavailable
	RecordDate       *string  `json:"record_date"`        // record date (YYYY-MM-DD) or nil when unavailable
	BCStartDate      *string  `json:"bc_start_date"`      // book closure start date (YYYY-MM-DD) or nil when unavailable
	BCEndDate        *string  `json:"bc_end_date"`        // book closure end date (YYYY-MM-DD) or nil when unavailable
	RatioFrom        *float64 `json:"ratio_from"`         // denominator or old share ratio for bonus, split or rights issues
	RatioTo          *float64 `json:"ratio_to"`           // numerator or new share ratio for bonus, split or rights issues
	DividendPerShare *float64 `json:"dividend_per_share"` // declared dividend per share in INR
	FaceValue        *float64 `json:"face_value"`         // share face value in INR
}

// RatioSnapshot represents valuation and profitability ratios from GET /v1/stocks/{ticker}/ratios.
// Values come from the pre-computed metrics snapshot or use on-read computation as a fallback when no snapshot exists.
// MarketCap is in INR (not INR crores).
type RatioSnapshot struct {
	AsOfDate             string   `json:"as_of_date"`             // snapshot date (YYYY-MM-DD)
	Price                *float64 `json:"price"`                  // closing price used for valuation ratios in INR
	MarketCap            *float64 `json:"market_cap"`             // market capitalization in INR crores
	SharesOutstanding    *float64 `json:"shares_outstanding"`     // total outstanding shares
	PERatio              *float64 `json:"pe_ratio"`               // price-to-earnings ratio
	PBRatio              *float64 `json:"pb_ratio"`               // price-to-book ratio
	BookValuePerShare    *float64 `json:"book_value_per_share"`   // book value per share in INR
	EPS                  *float64 `json:"eps"`                    // basic earnings per share in INR
	ROE                  *float64 `json:"roe"`                    // return on equity in percent
	ROCE                 *float64 `json:"roce"`                   // return on capital employed in percent
	DividendYield        *float64 `json:"dividend_yield"`         // trailing dividend yield in percent
	FaceValue            *float64 `json:"face_value"`             // share face value in INR
	Week52High           *float64 `json:"week_52_high"`           // 52-week high price in INR
	Week52Low            *float64 `json:"week_52_low"`            // 52-week low price in INR
	LastTradeDate        *string  `json:"last_trade_date"`        // latest trade date used for price ratios (YYYY-MM-DD)
	PriceStale           *bool    `json:"price_stale"`            // true when latest price data is stale
	FinancialsPeriodType *string  `json:"financials_period_type"` // period type of source financials ("quarterly" or "annual")
	FinancialsFiscalYear *string  `json:"financials_fiscal_year"` // fiscal year of source financials
}

// TechnicalIndicatorPoint represents one trading session of server-computed SMA, EMA, RSI
// and MACD values from GET /v1/stocks/{ticker}/technical-indicators.
// Indicator fields are nil when prior price history is not sufficient to compute them.
type TechnicalIndicatorPoint struct {
	TradeDate     string   `json:"trade_date"`     // trading session date (YYYY-MM-DD)
	Close         *float64 `json:"close"`          // closing price in INR
	SMA           *float64 `json:"sma"`            // simple moving average
	EMA           *float64 `json:"ema"`            // exponential moving average
	RSI           *float64 `json:"rsi"`            // relative strength index
	MACD          *float64 `json:"macd"`           // MACD line value
	MACDSignal    *float64 `json:"macd_signal"`    // MACD signal line value
	MACDHistogram *float64 `json:"macd_histogram"` // MACD histogram (MACD minus MACDSignal)
}
