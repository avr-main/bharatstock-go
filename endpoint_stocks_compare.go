package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/compare query parameters.
const (
	defaultStocksCompareSort  = "market_cap"
	defaultStocksCompareLimit = 20
	minStocksCompareLimit     = 1
	maxStocksCompareLimit     = 100
)

// RequestStocksCompare builds a request for GET /v1/stocks/compare.
// A zero-value RequestStocksCompare is not usable.
// Construct a RequestStocksCompare with [StocksService.Compare] and send the request with
// [RequestStocksCompare.Do].
// RequestStocksCompare is safe for concurrent use by multiple goroutines.
type RequestStocksCompare struct {
	client *Client
	sector string
	sort   string
	limit  int
}

// Compare builds a [RequestStocksCompare] to compare valuation and profitability ratios across active
// peers in sector.
// sector must match the exact sector name (for example, "Financial Services").
// Call [RequestStocksCompare.Do] to send the request.
func (ss *StocksService) Compare(sector string) RequestStocksCompare {
	return RequestStocksCompare{
		client: ss.getClient(),
		sector: sector,
		sort:   defaultStocksCompareSort,
		limit:  defaultStocksCompareLimit,
	}
}

// Sort sets the ranking metric ("market_cap", "pe_ratio", "pb_ratio", "roe" or "roce", case-insensitive).
// The default is "market_cap".
func (rsc RequestStocksCompare) Sort(sort string) RequestStocksCompare {
	rsc.sort = sort
	return rsc
}

// Limit sets the maximum number of peers to return, from 1 through 100.
// The default is 20.
func (rsc RequestStocksCompare) Limit(limit int) RequestStocksCompare {
	rsc.limit = limit
	return rsc
}

// queryBuilder validates comparison parameters and encodes them as URL query values.
func (rsc RequestStocksCompare) queryBuilder() (url.Values, error) {
	// Preserve sector case for exact server-side matching.
	sector, err := validateQuery(rsc.sector, "RequestStocksCompare", "sector")
	if err != nil {
		return nil, err
	}
	sort, err := validateAllowed(rsc.sort, allowedCompareSorts, "RequestStocksCompare", "sort")
	if err != nil {
		return nil, err
	}
	if err := validateLimit(rsc.limit, minStocksCompareLimit, maxStocksCompareLimit, "RequestStocksCompare", "limit"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("sector", sector)
	params.Set("sort", sort)
	params.Set("limit", strconv.Itoa(rsc.limit))
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/compare.
// If ctx is nil, rsc was not constructed with [StocksService.Compare] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsc RequestStocksCompare) Do(ctx context.Context) ([]ComparisonItem, error) {
	if rsc.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksCompare must be created with Client.Stocks.Compare", ErrInvalidArgument)
	}
	params, err := rsc.queryBuilder()
	if err != nil {
		return nil, err
	}
	var stocks []ComparisonItem
	if err := rsc.client.makeRequest(ctx, "/v1/stocks/compare", params, true, &stocks); err != nil {
		return nil, err
	}
	return stocks, nil
}
