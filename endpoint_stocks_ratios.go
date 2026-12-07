package bharatstock

import (
	"context"
	"fmt"
	"net/url"
)

// RequestStocksRatios builds a request for GET /v1/stocks/{ticker}/ratios.
// A zero-value RequestStocksRatios is not usable.
// Construct a RequestStocksRatios with [StocksService.Ratios] and send the request with
// [RequestStocksRatios.Do].
// RequestStocksRatios is safe for concurrent use by multiple goroutines.
type RequestStocksRatios struct {
	client      *Client
	ticker      string
	exchange    string
	exchangeSet bool
}

// Ratios builds a [RequestStocksRatios] for current valuation and profitability ratios of a stock.
// Results include P/E, P/B, ROE, ROCE, dividend yield, market cap, book value and 52-week price bounds.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksRatios.Do] to send the request.
func (ss *StocksService) Ratios(ticker string) RequestStocksRatios {
	return RequestStocksRatios{
		client: ss.getClient(),
		ticker: ticker,
	}
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsr RequestStocksRatios) Exchange(exchange string) RequestStocksRatios {
	rsr.exchange = exchange
	rsr.exchangeSet = true
	return rsr
}

// queryBuilder validates optional parameters for GET /v1/stocks/{ticker}/ratios and encodes them as URL query values.
func (rsr RequestStocksRatios) queryBuilder() (url.Values, error) {
	if !rsr.exchangeSet {
		return nil, nil
	}
	exchange, err := validateAllowed(rsr.exchange, allowedExchanges, "RequestStocksRatios", "exchange")
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("exchange", exchange)
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/ratios.
// If ctx is nil, rsr was not constructed with [StocksService.Ratios] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsr RequestStocksRatios) Do(ctx context.Context) (*RatioSnapshot, error) {
	if rsr.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksRatios must be created with Client.Stocks.Ratios", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsr.ticker, "RequestStocksRatios", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsr.queryBuilder()
	if err != nil {
		return nil, err
	}
	var snapshot RatioSnapshot
	if err := rsr.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/ratios", params, true, &snapshot); err != nil {
		return nil, err
	}
	return &snapshot, nil
}
