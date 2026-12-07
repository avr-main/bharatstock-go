package bharatstock

// MarketService groups market mover, price shocker and FII/DII activity endpoints.
// A zero-value MarketService is not usable.
// Access MarketService through [Client.Market].
// MarketService is safe for concurrent use by multiple goroutines.
type MarketService struct {
	client *Client
}

// getClient returns the underlying [*Client] or nil when ms is nil.
func (ms *MarketService) getClient() *Client {
	if ms == nil {
		return nil
	}
	return ms.client
}

// MoverItem represents one stock entry in a market mover list (top gainers, losers or most active by volume)
// from GET /v1/movers.
type MoverItem struct {
	Symbol      string   `json:"symbol"`       // exchange ticker symbol
	CompanyName string   `json:"company_name"` // registered company name
	TradeDate   string   `json:"trade_date"`   // trading session date (YYYY-MM-DD)
	Close       *float64 `json:"close"`        // closing price in INR or nil when unavailable
	PrevClose   *float64 `json:"prev_close"`   // previous session closing price in INR or nil when unavailable
	ChangePct   *float64 `json:"change_pct"`   // daily closing price change in percent or nil when unavailable
	Volume      *int64   `json:"volume"`       // traded volume in shares or nil when unavailable
}

// PriceShockerItem represents one stock from GET /v1/price-shockers whose closing price moved by
// the requested percentage threshold or more from the previous close.
type PriceShockerItem struct {
	Symbol      string   `json:"symbol"`       // exchange ticker symbol
	CompanyName string   `json:"company_name"` // registered company name
	TradeDate   string   `json:"trade_date"`   // trading session date (YYYY-MM-DD)
	Close       *float64 `json:"close"`        // closing price in INR or nil when unavailable
	PrevClose   *float64 `json:"prev_close"`   // previous session closing price in INR or nil when unavailable
	ChangePct   *float64 `json:"change_pct"`   // daily closing price change in percent or nil when unavailable
	Volume      *int64   `json:"volume"`       // traded volume in shares or nil when unavailable
}

// FIIDIIActivity represents the response envelope from GET /v1/market/fii-dii.
// Data contains daily [FIIDIIDay] cash-market flows ordered most recent date first.
type FIIDIIActivity struct {
	From  *string     `json:"from"`  // inclusive start date filter (YYYY-MM-DD) or nil when omitted
	To    *string     `json:"to"`    // inclusive end date filter (YYYY-MM-DD) or nil when omitted
	Count int         `json:"count"` // number of daily records returned in Data
	Data  []FIIDIIDay `json:"data"`  // daily FII and DII cash-market flows ordered most recent date first
}

// FIIDIIDay represents one trading day of market-wide Foreign Institutional Investor (FII) and
// Domestic Institutional Investor (DII) cash-market activity in INR crores.
// Positive net values indicate net buying.
type FIIDIIDay struct {
	Date    string   `json:"date"`     // trading session date (YYYY-MM-DD)
	FIIBuy  *float64 `json:"fii_buy"`  // gross FII cash purchases in INR crores or nil when unavailable
	FIISell *float64 `json:"fii_sell"` // gross FII cash sales in INR crores or nil when unavailable
	FIINet  *float64 `json:"fii_net"`  // net FII cash flow in INR crores or nil when unavailable
	DIIBuy  *float64 `json:"dii_buy"`  // gross DII cash purchases in INR crores or nil when unavailable
	DIISell *float64 `json:"dii_sell"` // gross DII cash sales in INR crores or nil when unavailable
	DIINet  *float64 `json:"dii_net"`  // net DII cash flow in INR crores or nil when unavailable
}
