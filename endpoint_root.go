package bharatstock

// ScreenerResult represents one stock row from GET /v1/screener with identity fields,
// 72 pre-computed daily metrics and price-freshness metadata.
//
// Pointer fields are nil when a metric or metadata value is absent or not computable.
// When PriceStale is true, PERatio, EarningsYield and PEGRatio are nil.
// MarketCap is in INR crores, AvgTurnover30D is in INR lakhs and all other rupee amounts are in INR.
type ScreenerResult struct {
	Symbol      string  `json:"symbol"`       // exchange ticker symbol
	CompanyName string  `json:"company_name"` // registered company name
	Sector      *string `json:"sector"`       // sector classification or nil when unavailable
	Exchange    string  `json:"exchange"`     // listing exchange ("NSE" or "BSE")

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
	TotalShares                 *float64 `json:"total_shares"`                    // total outstanding shares

	ComputedAt    *string `json:"computed_at"`     // timestamp when screener metrics were computed
	LastTradeDate *string `json:"last_trade_date"` // latest trade date used for price metrics (YYYY-MM-DD)
	PriceStale    *bool   `json:"price_stale"`     // true when latest price data is stale
}
