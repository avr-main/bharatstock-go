package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/deals/bulk query parameters.
const (
	defaultDealsBulkPageSize = 50
	minDealsBulkPageSize     = 1
	maxDealsBulkPageSize     = 200
)

// RequestDealsBulk builds a request for GET /v1/deals/bulk.
// A zero-value RequestDealsBulk is not usable.
// Construct a RequestDealsBulk with [DealsService.Bulk] and send it with
// [RequestDealsBulk.Do], [RequestDealsBulk.Iter] or [RequestDealsBulk.All].
// RequestDealsBulk is safe for concurrent use by multiple goroutines.
type RequestDealsBulk struct {
	client      *Client
	buySell     string
	buySellSet  bool
	page        int
	pageSize    int
	pageSizeSet bool
}

// Bulk builds a [RequestDealsBulk] for recent bulk deals across all stocks, ordered most recent first.
// Call [RequestDealsBulk.Do], [RequestDealsBulk.Iter] or [RequestDealsBulk.All] to fetch results.
func (ds *DealsService) Bulk() RequestDealsBulk {
	return RequestDealsBulk{
		client:   ds.getClient(),
		page:     defaultPage,
		pageSize: defaultDealsBulkPageSize,
	}
}

// BuySell filters deals by trade side ("BUY" or "SELL", case-insensitive).
// When omitted, results include BUY and SELL deals.
func (rdb RequestDealsBulk) BuySell(side string) RequestDealsBulk {
	rdb.buySell = side
	rdb.buySellSet = true
	return rdb
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rdb RequestDealsBulk) Page(page int) RequestDealsBulk {
	rdb.page = page
	return rdb
}

// PageSize sets the number of deals per page, from 1 through 200.
// When unset, the default is 50 for [RequestDealsBulk.Do] and 200 for [RequestDealsBulk.Iter].
func (rdb RequestDealsBulk) PageSize(pageSize int) RequestDealsBulk {
	rdb.pageSize = pageSize
	rdb.pageSizeSet = true
	return rdb
}

// queryBuilder validates bulk-deal parameters and encodes them as URL query values.
func (rdb RequestDealsBulk) queryBuilder() (url.Values, error) {
	if err := validatePage(rdb.page, "RequestDealsBulk"); err != nil {
		return nil, err
	}
	if err := validateLimit(rdb.pageSize, minDealsBulkPageSize, maxDealsBulkPageSize, "RequestDealsBulk", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rdb.page))
	params.Set("page_size", strconv.Itoa(rdb.pageSize))
	if rdb.buySellSet {
		buySell, err := validateAllowed(rdb.buySell, allowedBuySell, "RequestDealsBulk", "buy_sell")
		if err != nil {
			return nil, err
		}
		params.Set("buy_sell", buySell)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/deals/bulk for one page of results.
// If ctx is nil, rdb was not constructed with [DealsService.Bulk] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rdb RequestDealsBulk) Do(ctx context.Context) (*Page[MarketDealItem], error) {
	if rdb.client == nil {
		return nil, fmt.Errorf("%w: RequestDealsBulk must be created with Client.Deals.Bulk", ErrInvalidArgument)
	}
	params, err := rdb.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[MarketDealItem]
	if err := rdb.client.makeRequest(ctx, "/v1/deals/bulk", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [MarketDealItem] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestDealsBulk.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestDealsBulk.Do].
func (rdb RequestDealsBulk) Iter(ctx context.Context) iter.Seq2[MarketDealItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rdb.pageSizeSet {
		rdb = rdb.PageSize(maxDealsBulkPageSize)
	}
	return iterPages(ctx, rdb.page, func(ctx context.Context, page int) (*Page[MarketDealItem], error) {
		return rdb.Page(page).Do(ctx)
	})
}

// All fetches all matching [MarketDealItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestDealsBulk.Page] and [RequestDealsBulk.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For large result sets, early termination or page-level checkpointing, use [RequestDealsBulk.Iter]
// or [RequestDealsBulk.Page] with [RequestDealsBulk.Do].
func (rdb RequestDealsBulk) All(ctx context.Context) ([]MarketDealItem, error) {
	return collectAll(rdb.Page(defaultPage).PageSize(maxDealsBulkPageSize).Iter(ctx))
}
