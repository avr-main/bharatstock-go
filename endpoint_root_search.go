package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/search query parameters.
const (
	defaultSearchLimit = 10
	minSearchLimit     = 1
	maxSearchLimit     = 50
)

// RequestSearch builds a request for GET /v1/search.
// A zero-value RequestSearch is not usable.
// Construct a RequestSearch with [Client.Search] and send the request with [RequestSearch.Do].
// RequestSearch is safe for concurrent use by multiple goroutines.
type RequestSearch struct {
	client *Client
	query  string
	limit  int
}

// Search builds a [RequestSearch] for fuzzy search across ticker symbols and company names.
// Exact and prefix symbol matches rank ahead of substring and company-name matches, with active stocks first.
// Call [RequestSearch.Do] to send the request.
func (c *Client) Search(query string) RequestSearch {
	return RequestSearch{
		client: c,
		query:  query,
		limit:  defaultSearchLimit,
	}
}

// Limit sets the maximum number of results to return, from 1 through 50.
// The default is 10.
func (rs RequestSearch) Limit(limit int) RequestSearch {
	rs.limit = limit
	return rs
}

// queryBuilder validates search parameters and encodes them as URL query values.
func (rs RequestSearch) queryBuilder() (url.Values, error) {
	query, err := validateQuery(rs.query, "RequestSearch", "query")
	if err != nil {
		return nil, err
	}
	if err := validateLimit(rs.limit, minSearchLimit, maxSearchLimit, "RequestSearch", "limit"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(rs.limit))
	return params, nil
}

// Do validates parameters and sends GET /v1/search.
// If ctx is nil, rs was not constructed with [Client.Search], query is empty or limit is outside 1 to 50,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rs RequestSearch) Do(ctx context.Context) ([]StockSummary, error) {
	if rs.client == nil {
		return nil, fmt.Errorf("%w: RequestSearch must be created with Client.Search", ErrInvalidArgument)
	}
	params, err := rs.queryBuilder()
	if err != nil {
		return nil, err
	}
	var results []StockSummary
	if err := rs.client.makeRequest(ctx, "/v1/search", params, true, &results); err != nil {
		return nil, err
	}
	return results, nil
}
