package bharatstock

// IndicesService groups NSE index listing and historical price endpoints.
// A zero-value IndicesService is not usable.
// Access IndicesService through [Client.Indices].
// IndicesService is safe for concurrent use by multiple goroutines.
type IndicesService struct {
	client *Client
}

// getClient returns the underlying [*Client] or nil when is is nil.
func (is *IndicesService) getClient() *Client {
	if is == nil {
		return nil
	}
	return is.client
}

// IndexSummary represents one tracked NSE index from GET /v1/indices.
type IndexSummary struct {
	Name     string  `json:"name"`      // NSE index name (for example, "NIFTY 50")
	Category *string `json:"category"`  // index category (for example, "BROAD MARKET INDICES" or "SECTORAL INDICES") or nil when unavailable
	IsActive bool    `json:"is_active"` // true when the index is actively tracked
}

// IndexPricePoint represents one trading session of historical end-of-day OHLCV and turnover data
// for an NSE index from GET /v1/indices/{name}/prices.
type IndexPricePoint struct {
	TradeDate      string   `json:"trade_date"`      // trading session date (YYYY-MM-DD)
	Open           *float64 `json:"open"`            // opening index level or nil when unavailable
	High           *float64 `json:"high"`            // intraday high index level or nil when unavailable
	Low            *float64 `json:"low"`             // intraday low index level or nil when unavailable
	Close          *float64 `json:"close"`           // closing index level or nil when unavailable
	TurnoverCrores *float64 `json:"turnover_crores"` // constituent turnover in INR crores or nil when unavailable
	Volume         *int64   `json:"volume"`          // total constituent traded volume in shares or nil when unavailable
}
