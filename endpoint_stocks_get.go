package bharatstock

import (
	"context"
	"fmt"
	"net/url"
)

// RequestStocksGet builds a request for GET /v1/stocks/{ticker}.
// A zero-value RequestStocksGet is not usable.
// Construct a RequestStocksGet with [StocksService.Get] and send the request with [RequestStocksGet.Do].
// RequestStocksGet is safe for concurrent use by multiple goroutines.
type RequestStocksGet struct {
	client      *Client
	ticker      string
	exchange    string
	exchangeSet bool
}

// Get builds a [RequestStocksGet] for company metadata, latest end-of-day price, daily metrics,
// and mutual fund holdings summary for one stock.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN (for example, "INE0N6U01018").
// Call [RequestStocksGet.Do] to send the request.
func (ss *StocksService) Get(ticker string) RequestStocksGet {
	return RequestStocksGet{
		client: ss.getClient(),
		ticker: ticker,
	}
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsg RequestStocksGet) Exchange(exchange string) RequestStocksGet {
	rsg.exchange = exchange
	rsg.exchangeSet = true
	return rsg
}

// queryBuilder validates optional parameters and encodes them as URL query values.
func (rsg RequestStocksGet) queryBuilder() (url.Values, error) {
	if rsg.exchangeSet {
		exchange, err := validateAllowed(rsg.exchange, allowedExchanges, "RequestStocksGet", "exchange")
		if err != nil {
			return nil, err
		}
		params := url.Values{}
		params.Set("exchange", exchange)
		return params, nil
	}
	return nil, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}.
// If ctx is nil, rsg was not constructed with [StocksService.Get] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsg RequestStocksGet) Do(ctx context.Context) (*StockDetail, error) {
	if rsg.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksGet must be created with Client.Stocks.Get", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsg.ticker, "RequestStocksGet", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsg.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result StockDetail
	if err := rsg.client.makeRequest(ctx, "/v1/stocks/"+ticker, params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
