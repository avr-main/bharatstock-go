package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/movers query parameters.
const (
	defaultMarketMoversCategory = "gainers"
	defaultMarketMoversLimit    = 20
	minMarketMoversLimit        = 1
	maxMarketMoversLimit        = 100
)

// RequestMarketMovers builds a request for GET /v1/movers.
// A zero-value RequestMarketMovers is not usable.
// Construct a RequestMarketMovers with [MarketService.Movers] and send the request with
// [RequestMarketMovers.Do].
// RequestMarketMovers is safe for concurrent use by multiple goroutines.
type RequestMarketMovers struct {
	client   *Client
	category string
	limit    int
}

// Movers builds a [RequestMarketMovers] for top gainers, losers or most active stocks by volume
// on the most recent trading day.
// Call [RequestMarketMovers.Do] to send the request.
func (ms *MarketService) Movers() RequestMarketMovers {
	return RequestMarketMovers{
		client:   ms.getClient(),
		category: defaultMarketMoversCategory,
		limit:    defaultMarketMoversLimit,
	}
}

// Category selects the mover ranking ("gainers", "losers" or "active", case-insensitive).
// The default is "gainers".
func (rmm RequestMarketMovers) Category(category string) RequestMarketMovers {
	rmm.category = category
	return rmm
}

// Limit sets the maximum number of stocks to return, from 1 through 100.
// The default is 20.
func (rmm RequestMarketMovers) Limit(limit int) RequestMarketMovers {
	rmm.limit = limit
	return rmm
}

// queryBuilder validates mover parameters and encodes them as URL query values.
func (rmm RequestMarketMovers) queryBuilder() (url.Values, error) {
	category, err := validateAllowed(rmm.category, allowedMoverCategories, "RequestMarketMovers", "category")
	if err != nil {
		return nil, err
	}
	if err := validateLimit(rmm.limit, minMarketMoversLimit, maxMarketMoversLimit, "RequestMarketMovers", "limit"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("category", category)
	params.Set("limit", strconv.Itoa(rmm.limit))
	return params, nil
}

// Do validates parameters and sends GET /v1/movers.
// If ctx is nil, rmm was not constructed with [MarketService.Movers] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmm RequestMarketMovers) Do(ctx context.Context) ([]MoverItem, error) {
	if rmm.client == nil {
		return nil, fmt.Errorf("%w: RequestMarketMovers must be created with Client.Market.Movers", ErrInvalidArgument)
	}
	params, err := rmm.queryBuilder()
	if err != nil {
		return nil, err
	}
	var results []MoverItem
	if err := rmm.client.makeRequest(ctx, "/v1/movers", params, true, &results); err != nil {
		return nil, err
	}
	return results, nil
}
