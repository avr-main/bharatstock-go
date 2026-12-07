package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Bound values for GET /v1/stocks/quotes symbols query parameter.
const (
	minStocksQuotesSymbols = 1
	maxStocksQuotesSymbols = 50
)

// RequestStocksQuotes builds a request for GET /v1/stocks/quotes.
// A zero-value RequestStocksQuotes is not usable.
// Construct a RequestStocksQuotes with [StocksService.Quotes] and send the request with
// [RequestStocksQuotes.Do].
// RequestStocksQuotes is safe for concurrent use by multiple goroutines.
type RequestStocksQuotes struct {
	client  *Client
	symbols []string
}

// Quotes builds a [RequestStocksQuotes] to fetch the latest price snapshot for 1 to 50 ticker
// symbols in one request.
// Each argument accepts one symbol or a comma-separated list of symbols.
// Call [RequestStocksQuotes.Add] to append more symbols and call [RequestStocksQuotes.Do] to send
// the request.
func (ss *StocksService) Quotes(symbols ...string) RequestStocksQuotes {
	return RequestStocksQuotes{
		client:  ss.getClient(),
		symbols: slices.Clone(symbols),
	}
}

// Add appends one or more ticker symbols and returns a copy of rsq without modifying the receiver.
// If symbols is empty, Add returns rsq unchanged.
func (rsq RequestStocksQuotes) Add(symbols ...string) RequestStocksQuotes {
	if len(symbols) == 0 {
		return rsq
	}
	rsq.symbols = slices.Concat(rsq.symbols, symbols)
	return rsq
}

// queryBuilder validates requested symbols and encodes them as a comma-separated query value.
func (rsq RequestStocksQuotes) queryBuilder() (url.Values, error) {
	cleaned := make([]string, 0, len(rsq.symbols))
	for _, raw := range rsq.symbols {
		for _, part := range strings.Split(raw, ",") {
			sym, err := validateQuery(part, "RequestStocksQuotes", "symbol")
			if err != nil {
				return nil, err
			}
			cleaned = append(cleaned, sym)
		}
	}
	if err := validateLimit(len(cleaned), minStocksQuotesSymbols, maxStocksQuotesSymbols, "RequestStocksQuotes", "symbols"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("symbols", strings.Join(cleaned, ","))
	return params, nil
}

// Do validates the symbol list and sends GET /v1/stocks/quotes.
// If ctx is nil, rsq was not constructed with [StocksService.Quotes] or symbol validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Validation requires 1 to 50 non-empty ticker symbols.
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsq RequestStocksQuotes) Do(ctx context.Context) ([]QuoteItem, error) {
	if rsq.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksQuotes must be created with Client.Stocks.Quotes", ErrInvalidArgument)
	}
	params, err := rsq.queryBuilder()
	if err != nil {
		return nil, err
	}
	var quotes []QuoteItem
	if err := rsq.client.makeRequest(ctx, "/v1/stocks/quotes", params, true, &quotes); err != nil {
		return nil, err
	}
	return quotes, nil
}
