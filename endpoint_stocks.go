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
	Symbol        string        `json:"symbol"`          // exchange ticker symbol
	ISIN          string        `json:"isin"`            // International Securities Identification Number
	CompanyName   string        `json:"company_name"`    // registered company name
	Sector        *string       `json:"sector"`          // sector classification or nil when unavailable
	Exchange      string        `json:"exchange"`        // listing exchange ("NSE" or "BSE")
	IsActive      bool          `json:"is_active"`       // true when the listing is active
	MarketCap     *float64      `json:"market_cap"`      // market capitalization in INR or nil when unavailable
	MarketCapRank *int          `json:"market_cap_rank"` // market capitalization rank nil when unavailable
	DataCoverage  *DataCoverage `json:"data_coverage"`   // structural data availability flags or nil when omitted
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
