package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/indices/{name}/prices query parameters.
const (
	defaultIndicesPricesPageSize = 100
	minIndicesPricesPageSize     = 1
	maxIndicesPricesPageSize     = 1000
)

// RequestIndicesPrices builds a request for GET /v1/indices/{name}/prices.
// A zero-value RequestIndicesPrices is not usable.
// Construct a RequestIndicesPrices with [IndicesService.Prices] and send it with
// [RequestIndicesPrices.Do], [RequestIndicesPrices.Iter] or [RequestIndicesPrices.All].
// RequestIndicesPrices is safe for concurrent use by multiple goroutines.
type RequestIndicesPrices struct {
	client      *Client
	name        string
	from        string
	fromSet     bool
	to          string
	toSet       bool
	page        int
	pageSize    int
	pageSizeSet bool
}

// Prices builds a [RequestIndicesPrices] for historical daily end-of-day levels of an NSE index
// (for example, "NIFTY 50"), optionally bounded by a date range.
// Call [RequestIndicesPrices.Do], [RequestIndicesPrices.Iter] or [RequestIndicesPrices.All] to
// fetch results.
func (is *IndicesService) Prices(name string) RequestIndicesPrices {
	return RequestIndicesPrices{
		client:   is.getClient(),
		name:     name,
		page:     defaultPage,
		pageSize: defaultIndicesPricesPageSize,
	}
}

// From sets the inclusive start date filter in YYYY-MM-DD format (for example, "2026-08-01").
// If date is empty or malformed, [RequestIndicesPrices.Do] returns an error that wraps [ErrInvalidArgument].
func (rip RequestIndicesPrices) From(date string) RequestIndicesPrices {
	rip.from = date
	rip.fromSet = true
	return rip
}

// To sets the inclusive end date filter in YYYY-MM-DD format (for example, "2026-08-31").
// If date is empty, malformed or earlier than [RequestIndicesPrices.From],
// [RequestIndicesPrices.Do] returns an error that wraps [ErrInvalidArgument].
func (rip RequestIndicesPrices) To(date string) RequestIndicesPrices {
	rip.to = date
	rip.toSet = true
	return rip
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rip RequestIndicesPrices) Page(page int) RequestIndicesPrices {
	rip.page = page
	return rip
}

// PageSize sets the number of daily index price rows per page, from 1 through 1000.
// When unset, the default is 100 for [RequestIndicesPrices.Do] and 1000 for
// [RequestIndicesPrices.Iter].
func (rip RequestIndicesPrices) PageSize(pageSize int) RequestIndicesPrices {
	rip.pageSize = pageSize
	rip.pageSizeSet = true
	return rip
}

// queryBuilder validates index price history parameters and encodes them as URL query values.
func (rip RequestIndicesPrices) queryBuilder() (url.Values, error) {
	if err := validatePage(rip.page, "RequestIndicesPrices"); err != nil {
		return nil, err
	}
	if err := validateLimit(rip.pageSize, minIndicesPricesPageSize, maxIndicesPricesPageSize, "RequestIndicesPrices", "page_size"); err != nil {
		return nil, err
	}
	from, to, err := validateDateRange(rip.from, rip.fromSet, rip.to, rip.toSet, "RequestIndicesPrices")
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rip.page))
	params.Set("page_size", strconv.Itoa(rip.pageSize))
	if from != "" {
		params.Set("from", from)
	}
	if to != "" {
		params.Set("to", to)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/indices/{name}/prices for one page of results.
// If ctx is nil, rip was not constructed with [IndicesService.Prices] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rip RequestIndicesPrices) Do(ctx context.Context) (*Page[IndexPricePoint], error) {
	if rip.client == nil {
		return nil, fmt.Errorf("%w: RequestIndicesPrices must be created with Client.Indices.Prices", ErrInvalidArgument)
	}
	// Path-escape spaces and special characters in index names (for example, "NIFTY 50" to "NIFTY%2050").
	name, err := validatePathSegment(rip.name, "RequestIndicesPrices", "name")
	if err != nil {
		return nil, err
	}
	params, err := rip.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[IndexPricePoint]
	if err := rip.client.makeRequest(ctx, "/v1/indices/"+name+"/prices", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [IndexPricePoint] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestIndicesPrices.PageSize] is unset, Iter defaults to 1000 results per page.
// Validation, API and response-size errors match [RequestIndicesPrices.Do].
func (rip RequestIndicesPrices) Iter(ctx context.Context) iter.Seq2[IndexPricePoint, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rip.pageSizeSet {
		rip = rip.PageSize(maxIndicesPricesPageSize)
	}
	return iterPages(ctx, rip.page, func(ctx context.Context, page int) (*Page[IndexPricePoint], error) {
		return rip.Page(page).Do(ctx)
	})
}

// All fetches all matching [IndexPricePoint] rows sequentially from page 1 at 1000 results per page.
// All overrides chained [RequestIndicesPrices.Page] and [RequestIndicesPrices.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For long histories, early termination or page-level checkpointing, use
// [RequestIndicesPrices.Iter] or [RequestIndicesPrices.Page] with [RequestIndicesPrices.Do].
func (rip RequestIndicesPrices) All(ctx context.Context) ([]IndexPricePoint, error) {
	return collectAll(rip.Page(defaultPage).PageSize(maxIndicesPricesPageSize).Iter(ctx))
}
