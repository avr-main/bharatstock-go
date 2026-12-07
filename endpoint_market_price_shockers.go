package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/price-shockers query parameters.
const (
	defaultMarketPriceShockersMinChangePct = 5.0
	maxMarketPriceShockersMinChangePct     = 100.0
	defaultMarketPriceShockersDirection    = "both"
	defaultMarketPriceShockersLimit        = 50
	minMarketPriceShockersLimit            = 1
	maxMarketPriceShockersLimit            = 200
)

// RequestMarketPriceShockers builds a request for GET /v1/price-shockers.
// A zero-value RequestMarketPriceShockers is not usable.
// Construct a RequestMarketPriceShockers with [MarketService.PriceShockers] and send the request
// with [RequestMarketPriceShockers.Do].
// RequestMarketPriceShockers is safe for concurrent use by multiple goroutines.
type RequestMarketPriceShockers struct {
	client       *Client
	minChangePct float64
	direction    string
	limit        int
}

// PriceShockers builds a [RequestMarketPriceShockers] for stocks whose closing price moved by the
// minimum percentage threshold or more on the most recent trading day.
// The API orders results with the largest moves first.
// Call [RequestMarketPriceShockers.Do] to send the request.
func (ms *MarketService) PriceShockers() RequestMarketPriceShockers {
	return RequestMarketPriceShockers{
		client:       ms.getClient(),
		minChangePct: defaultMarketPriceShockersMinChangePct,
		direction:    defaultMarketPriceShockersDirection,
		limit:        defaultMarketPriceShockersLimit,
	}
}

// MinChangePct sets the minimum absolute percentage change from the previous close.
// pct must be finite, more than 0, and 100 or less.
// The default is 5.0.
func (rmps RequestMarketPriceShockers) MinChangePct(pct float64) RequestMarketPriceShockers {
	rmps.minChangePct = pct
	return rmps
}

// Direction filters price moves by sign ("up", "down" or "both", case-insensitive).
// The default is "both".
func (rmps RequestMarketPriceShockers) Direction(direction string) RequestMarketPriceShockers {
	rmps.direction = direction
	return rmps
}

// Limit sets the maximum number of qualifying stocks to return, from 1 through 200.
// The default is 50.
func (rmps RequestMarketPriceShockers) Limit(limit int) RequestMarketPriceShockers {
	rmps.limit = limit
	return rmps
}

// queryBuilder validates price-shocker parameters and encodes them as URL query values.
func (rmps RequestMarketPriceShockers) queryBuilder() (url.Values, error) {
	if err := validateFiniteFloat(rmps.minChangePct, "RequestMarketPriceShockers", "min_change_pct"); err != nil {
		return nil, err
	}
	if rmps.minChangePct <= 0 || rmps.minChangePct > maxMarketPriceShockersMinChangePct {
		return nil, fmt.Errorf("%w: RequestMarketPriceShockers min_change_pct must be more than 0 and %g or less (got %v)", ErrInvalidArgument, maxMarketPriceShockersMinChangePct, rmps.minChangePct)
	}
	direction, err := validateAllowed(rmps.direction, allowedShockerDirections, "RequestMarketPriceShockers", "direction")
	if err != nil {
		return nil, err
	}
	if err := validateLimit(rmps.limit, minMarketPriceShockersLimit, maxMarketPriceShockersLimit, "RequestMarketPriceShockers", "limit"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("min_change_pct", strconv.FormatFloat(rmps.minChangePct, 'f', -1, 64))
	params.Set("direction", direction)
	params.Set("limit", strconv.Itoa(rmps.limit))
	return params, nil
}

// Do validates parameters and sends GET /v1/price-shockers.
// If ctx is nil, rmps was not constructed with [MarketService.PriceShockers] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmps RequestMarketPriceShockers) Do(ctx context.Context) ([]PriceShockerItem, error) {
	if rmps.client == nil {
		return nil, fmt.Errorf("%w: RequestMarketPriceShockers must be created with Client.Market.PriceShockers", ErrInvalidArgument)
	}
	params, err := rmps.queryBuilder()
	if err != nil {
		return nil, err
	}
	var results []PriceShockerItem
	if err := rmps.client.makeRequest(ctx, "/v1/price-shockers", params, true, &results); err != nil {
		return nil, err
	}
	return results, nil
}
