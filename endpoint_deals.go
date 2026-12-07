package bharatstock

type DealsService struct {
	client *Client
}

func (ds *DealsService) getClient() *Client {
	if ds == nil {
		return nil
	}
	return ds.client
}

// DealItem represents one bulk or block deal for one stock from
// GET /v1/stocks/{ticker}/bulk-deals and GET /v1/stocks/{ticker}/block-deals.
type DealItem struct {
	DealDate   string   `json:"deal_date"`   // trade date (YYYY-MM-DD)
	ClientName string   `json:"client_name"` // counterparty client name
	BuySell    string   `json:"buy_sell"`    // trade side ("BUY" or "SELL")
	Quantity   *int64   `json:"quantity"`    // traded quantity in shares or nil when unavailable
	AvgPrice   *float64 `json:"avg_price"`   // average trade price in INR or nil when unavailable
	Remarks    *string  `json:"remarks"`     // exchange disclosure remarks or nil when unavailable
}

// InsiderTradeItem represents one insider or promoter disclosure under SEBI PIT for one stock from
// GET /v1/stocks/{ticker}/insider-trades.
type InsiderTradeItem struct {
	AcquirerName        string   `json:"acquirer_name"`         // name of the insider or promoter
	PersonCategory      *string  `json:"person_category"`       // SEBI person category or nil when unavailable
	IsPromoter          bool     `json:"is_promoter"`           // true when the person belongs to the promoter group
	TransactionType     string   `json:"transaction_type"`      // trade direction ("acquisition" or "disposal")
	Quantity            *int64   `json:"quantity"`              // traded quantity in shares or nil when unavailable
	Value               *float64 `json:"value"`                 // disclosed trade value in INR or nil when unavailable
	SharesBeforePct     *float64 `json:"shares_before_pct"`     // shareholding percentage before the trade or nil when unavailable
	SharesAfterPct      *float64 `json:"shares_after_pct"`      // shareholding percentage after the trade or nil when unavailable
	Mode                *string  `json:"mode"`                  // transaction mode (for example, market purchase) or nil when unavailable
	Regulation          *string  `json:"regulation"`            // SEBI PIT regulation or nil when unavailable
	IntimationDate      *string  `json:"intimation_date"`       // exchange intimation date (YYYY-MM-DD) or nil when unavailable
	AcquisitionFromDate *string  `json:"acquisition_from_date"` // transaction start date (YYYY-MM-DD) or nil when unavailable
	AcquisitionToDate   *string  `json:"acquisition_to_date"`   // transaction end date (YYYY-MM-DD) or nil when unavailable
	Remarks             *string  `json:"remarks"`               // disclosure remarks or nil when unavailable
}
