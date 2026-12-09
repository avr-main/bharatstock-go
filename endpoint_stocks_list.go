package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks query parameters.
const (
	defaultStocksListPageSize   = 50
	minStocksListPageSize       = 1
	maxStocksListPageSize       = 200
	defaultStocksListActiveOnly = true
)

// RequestStocksList builds a request for GET /v1/stocks.
// A zero-value RequestStocksList is not usable.
// Construct a RequestStocksList with [StocksService.List] and send it with
// [RequestStocksList.Do], [RequestStocksList.Iter] or [RequestStocksList.All].
// RequestStocksList is safe for concurrent use by multiple goroutines.
type RequestStocksList struct {
	client       *Client
	page         int
	pageSize     int
	pageSizeSet  bool
	query        string
	querySet     bool
	sector       string
	sectorSet    bool
	activeOnly   bool
	status       string
	statusSet    bool
	tradingOn    string
	tradingOnSet bool
}

// List builds a [RequestStocksList] to list stocks, optionally filtered by search text, sector
// or active status.
// Call [RequestStocksList.Do], [RequestStocksList.Iter] or [RequestStocksList.All] to fetch results.
func (ss *StocksService) List() RequestStocksList {
	return RequestStocksList{
		client:     ss.getClient(),
		page:       defaultPage,
		pageSize:   defaultStocksListPageSize,
		activeOnly: defaultStocksListActiveOnly,
	}
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsl RequestStocksList) Page(page int) RequestStocksList {
	rsl.page = page
	return rsl
}

// PageSize sets the number of stocks per page, from 1 through 200.
// When unset, the default is 50 for [RequestStocksList.Do] and 200 for [RequestStocksList.Iter].
func (rsl RequestStocksList) PageSize(pageSize int) RequestStocksList {
	rsl.pageSize = pageSize
	rsl.pageSizeSet = true
	return rsl
}

// Query filters stocks by symbol or company name.
func (rsl RequestStocksList) Query(q string) RequestStocksList {
	rsl.query = q
	rsl.querySet = true
	return rsl
}

// Sector filters stocks by exact sector name.
func (rsl RequestStocksList) Sector(sector string) RequestStocksList {
	rsl.sector = sector
	rsl.sectorSet = true
	return rsl
}

// ActiveOnly excludes delisted stocks when true.
// The default is true.
// Pass false to include active and delisted stocks.
func (rsl RequestStocksList) ActiveOnly(activeOnly bool) RequestStocksList {
	rsl.activeOnly = activeOnly
	return rsl
}

// Status filters stocks by listing status ("listed" or "delisted", case-insensitive).
// When set, Status replaces [RequestStocksList.ActiveOnly] on the request.
// "delisted" returns delisted companies ordered most recently traded first.
func (rsl RequestStocksList) Status(status string) RequestStocksList {
	rsl.status = status
	rsl.statusSet = true
	return rsl
}

// TradingOn filters to companies trading on a historical date (YYYY-MM-DD, from 2015-01-01).
// Results include listed and delisted companies that traded on that date.
// Requires a Developer plan or higher.
func (rsl RequestStocksList) TradingOn(date string) RequestStocksList {
	rsl.tradingOn = date
	rsl.tradingOnSet = true
	return rsl
}

// queryBuilder validates stock-list parameters and encodes them as URL query values.
func (rsl RequestStocksList) queryBuilder() (url.Values, error) {
	if err := validatePage(rsl.page, "RequestStocksList"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsl.pageSize, minStocksListPageSize, maxStocksListPageSize, "RequestStocksList", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rsl.page))
	params.Set("page_size", strconv.Itoa(rsl.pageSize))
	if rsl.statusSet {
		status, err := validateAllowed(rsl.status, allowedStockStatuses, "RequestStocksList", "status")
		if err != nil {
			return nil, err
		}
		params.Set("status", status)
	} else {
		params.Set("active_only", strconv.FormatBool(rsl.activeOnly))
	}
	if rsl.querySet {
		qry, err := validateQuery(rsl.query, "RequestStocksList", "query")
		if err != nil {
			return nil, err
		}
		params.Set("q", qry)
	}
	if rsl.sectorSet {
		// Preserve sector case for exact server-side matching.
		sector, err := validateQuery(rsl.sector, "RequestStocksList", "sector")
		if err != nil {
			return nil, err
		}
		params.Set("sector", sector)
	}
	if rsl.tradingOnSet {
		tradingOn, err := validateDate(rsl.tradingOn, "RequestStocksList", "trading_on")
		if err != nil {
			return nil, err
		}
		params.Set("trading_on", tradingOn)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks for one page of results.
// If ctx is nil, rsl was not constructed with [StocksService.List] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsl RequestStocksList) Do(ctx context.Context) (*Page[StockSummary], error) {
	if rsl.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksList must be created with Client.Stocks.List", ErrInvalidArgument)
	}
	params, err := rsl.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[StockSummary]
	if err := rsl.client.makeRequest(ctx, "/v1/stocks", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [StockSummary] rows across pages starting
// from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksList.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestStocksList.Do].
func (rsl RequestStocksList) Iter(ctx context.Context) iter.Seq2[StockSummary, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsl.pageSizeSet {
		rsl = rsl.PageSize(maxStocksListPageSize)
	}
	return iterPages(ctx, rsl.page, func(ctx context.Context, page int) (*Page[StockSummary], error) {
		return rsl.Page(page).Do(ctx)
	})
}

// All fetches all matching [StockSummary] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestStocksList.Page] and [RequestStocksList.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For large result sets, early termination or page-level checkpointing, use [RequestStocksList.Iter]
// or [RequestStocksList.Page] with [RequestStocksList.Do].
func (rsl RequestStocksList) All(ctx context.Context) ([]StockSummary, error) {
	return collectAll(rsl.Page(defaultPage).PageSize(maxStocksListPageSize).Iter(ctx))
}
