package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/market/fii-dii query parameters.
const (
	defaultMarketFIIDIILimit  = 30
	minMarketFIIDIILimit      = 1
	maxMarketFIIDIILimit      = 365
	defaultMarketFIIDIILatest = false
)

// RequestMarketFIIDII builds a request for GET /v1/market/fii-dii.
// A zero-value RequestMarketFIIDII is not usable.
// Construct a RequestMarketFIIDII with [MarketService.FIIDII] and send the request with
// [RequestMarketFIIDII.Do].
// RequestMarketFIIDII is safe for concurrent use by multiple goroutines.
type RequestMarketFIIDII struct {
	client  *Client
	from    string
	fromSet bool
	to      string
	toSet   bool
	limit   int
	latest  bool
}

// FIIDII builds a [RequestMarketFIIDII] for daily market-wide FII and DII cash-market activity in
// INR crores, ordered most recent trading day first.
// Call [RequestMarketFIIDII.Do] to send the request.
func (ms *MarketService) FIIDII() RequestMarketFIIDII {
	return RequestMarketFIIDII{
		client: ms.getClient(),
		limit:  defaultMarketFIIDIILimit,
		latest: defaultMarketFIIDIILatest,
	}
}

// From sets the inclusive start date filter in YYYY-MM-DD format.
// When omitted, the API defaults to 30 days ago.
// When [RequestMarketFIIDII.Latest] is true, [RequestMarketFIIDII.Do] validates From locally and
// omits it from the query string.
// If date is empty or malformed, [RequestMarketFIIDII.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfd RequestMarketFIIDII) From(date string) RequestMarketFIIDII {
	rmfd.from = date
	rmfd.fromSet = true
	return rmfd
}

// To sets the inclusive end date filter in YYYY-MM-DD format.
// When omitted, the API defaults to today.
// When [RequestMarketFIIDII.Latest] is true, [RequestMarketFIIDII.Do] validates To locally and
// omits it from the query string.
// If date is empty, malformed or earlier than [RequestMarketFIIDII.From],
// [RequestMarketFIIDII.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfd RequestMarketFIIDII) To(date string) RequestMarketFIIDII {
	rmfd.to = date
	rmfd.toSet = true
	return rmfd
}

// Limit sets the maximum number of trading days to return, from 1 through 365.
// The default is 30.
// When [RequestMarketFIIDII.Latest] is true, [RequestMarketFIIDII.Do] validates Limit locally and
// omits it from the query string.
func (rmfd RequestMarketFIIDII) Limit(limit int) RequestMarketFIIDII {
	rmfd.limit = limit
	return rmfd
}

// Latest requests only the most recent trading day snapshot when true.
// The default is false.
// When true, [RequestMarketFIIDII.Do] validates chained parameters locally and omits from, to, and
// limit from the query string.
func (rmfd RequestMarketFIIDII) Latest(latest bool) RequestMarketFIIDII {
	rmfd.latest = latest
	return rmfd
}

// queryBuilder validates FII/DII parameters and encodes them as URL query values.
func (rmfd RequestMarketFIIDII) queryBuilder() (url.Values, error) {
	// Validate limit and set date bounds before checking latest so invalid chained inputs still fail.
	if err := validateLimit(rmfd.limit, minMarketFIIDIILimit, maxMarketFIIDIILimit, "RequestMarketFIIDII", "limit"); err != nil {
		return nil, err
	}
	from, to, err := validateDateRange(rmfd.from, rmfd.fromSet, rmfd.to, rmfd.toSet, "RequestMarketFIIDII")
	if err != nil {
		return nil, err
	}
	// When latest is true, omit from, to, and limit because the server ignores them.
	params := url.Values{}
	params.Set("latest", strconv.FormatBool(rmfd.latest))
	if rmfd.latest {
		return params, nil
	}
	params.Set("limit", strconv.Itoa(rmfd.limit))
	if from != "" {
		params.Set("from", from)
	}
	if to != "" {
		params.Set("to", to)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/market/fii-dii.
// If ctx is nil, rmfd was not constructed with [MarketService.FIIDII] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfd RequestMarketFIIDII) Do(ctx context.Context) (*FIIDIIActivity, error) {
	if rmfd.client == nil {
		return nil, fmt.Errorf("%w: RequestMarketFIIDII must be created with Client.Market.FIIDII", ErrInvalidArgument)
	}
	params, err := rmfd.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result FIIDIIActivity
	if err := rmfd.client.makeRequest(ctx, "/v1/market/fii-dii", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
