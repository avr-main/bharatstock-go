package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/deals/block query parameters.
const (
	defaultDealsBlockPageSize = 50
	minDealsBlockPageSize     = 1
	maxDealsBlockPageSize     = 200
)

// RequestDealsBlock builds a request for GET /v1/deals/block.
// A zero-value RequestDealsBlock is not usable.
// Construct a RequestDealsBlock with [DealsService.Block] and send it with
// [RequestDealsBlock.Do], [RequestDealsBlock.Iter] or [RequestDealsBlock.All].
// RequestDealsBlock is safe for concurrent use by multiple goroutines.
type RequestDealsBlock struct {
	client      *Client
	buySell     string
	buySellSet  bool
	page        int
	pageSize    int
	pageSizeSet bool
}

// Block builds a [RequestDealsBlock] for recent block deals across all stocks, ordered most recent first.
// Call [RequestDealsBlock.Do], [RequestDealsBlock.Iter] or [RequestDealsBlock.All] to fetch results.
func (ds *DealsService) Block() RequestDealsBlock {
	return RequestDealsBlock{
		client:   ds.getClient(),
		page:     defaultPage,
		pageSize: defaultDealsBlockPageSize,
	}
}

// BuySell filters deals by trade side ("BUY" or "SELL", case-insensitive).
// When omitted, results include BUY and SELL deals.
func (rdb RequestDealsBlock) BuySell(side string) RequestDealsBlock {
	rdb.buySell = side
	rdb.buySellSet = true
	return rdb
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rdb RequestDealsBlock) Page(page int) RequestDealsBlock {
	rdb.page = page
	return rdb
}

// PageSize sets the number of deals per page, from 1 through 200.
// When unset, the default is 50 for [RequestDealsBlock.Do] and 200 for [RequestDealsBlock.Iter].
func (rdb RequestDealsBlock) PageSize(pageSize int) RequestDealsBlock {
	rdb.pageSize = pageSize
	rdb.pageSizeSet = true
	return rdb
}

// queryBuilder validates block-deal parameters and encodes them as URL query values.
func (rdb RequestDealsBlock) queryBuilder() (url.Values, error) {
	if err := validatePage(rdb.page, "RequestDealsBlock"); err != nil {
		return nil, err
	}
	if err := validateLimit(rdb.pageSize, minDealsBlockPageSize, maxDealsBlockPageSize, "RequestDealsBlock", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rdb.page))
	params.Set("page_size", strconv.Itoa(rdb.pageSize))
	if rdb.buySellSet {
		buySell, err := validateAllowed(rdb.buySell, allowedBuySell, "RequestDealsBlock", "buy_sell")
		if err != nil {
			return nil, err
		}
		params.Set("buy_sell", buySell)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/deals/block for one page of results.
// If ctx is nil, rdb was not constructed with [DealsService.Block] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rdb RequestDealsBlock) Do(ctx context.Context) (*Page[MarketDealItem], error) {
	if rdb.client == nil {
		return nil, fmt.Errorf("%w: RequestDealsBlock must be created with Client.Deals.Block", ErrInvalidArgument)
	}
	params, err := rdb.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[MarketDealItem]
	if err := rdb.client.makeRequest(ctx, "/v1/deals/block", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [MarketDealItem] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestDealsBlock.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestDealsBlock.Do].
func (rdb RequestDealsBlock) Iter(ctx context.Context) iter.Seq2[MarketDealItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rdb.pageSizeSet {
		rdb = rdb.PageSize(maxDealsBlockPageSize)
	}
	return iterPages(ctx, rdb.page, func(ctx context.Context, page int) (*Page[MarketDealItem], error) {
		return rdb.Page(page).Do(ctx)
	})
}

// All fetches all matching [MarketDealItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestDealsBlock.Page] and [RequestDealsBlock.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For large result sets, early termination or page-level checkpointing, use [RequestDealsBlock.Iter]
// or [RequestDealsBlock.Page] with [RequestDealsBlock.Do].
func (rdb RequestDealsBlock) All(ctx context.Context) ([]MarketDealItem, error) {
	return collectAll(rdb.Page(defaultPage).PageSize(maxDealsBlockPageSize).Iter(ctx))
}
