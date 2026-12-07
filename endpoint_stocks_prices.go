package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/prices query parameters.
const (
	defaultStocksPricesPageSize = 100
	minStocksPricesPageSize     = 1
	maxStocksPricesPageSize     = 1000
)

// RequestStocksPrices builds a request for GET /v1/stocks/{ticker}/prices.
// A zero-value RequestStocksPrices is not usable.
// Construct a RequestStocksPrices with [StocksService.Prices] and send it with
// [RequestStocksPrices.Do], [RequestStocksPrices.Iter] or [RequestStocksPrices.All].
// RequestStocksPrices is safe for concurrent use by multiple goroutines.
type RequestStocksPrices struct {
	client      *Client
	ticker      string
	from        string
	fromSet     bool
	to          string
	toSet       bool
	page        int
	pageSize    int
	pageSizeSet bool
	exchange    string
	exchangeSet bool
}

// Prices builds a [RequestStocksPrices] for historical daily end-of-day prices of a stock,
// including delivery data and corporate-action-adjusted closing prices.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksPrices.Do], [RequestStocksPrices.Iter] or [RequestStocksPrices.All]
// to fetch results.
func (ss *StocksService) Prices(ticker string) RequestStocksPrices {
	return RequestStocksPrices{
		client:   ss.getClient(),
		ticker:   ticker,
		page:     defaultPage,
		pageSize: defaultStocksPricesPageSize,
	}
}

// From sets the inclusive start date filter in YYYY-MM-DD format (for example, "2025-01-01").
// If date is empty or malformed, [RequestStocksPrices.Do] returns an error that wraps [ErrInvalidArgument].
func (rsp RequestStocksPrices) From(date string) RequestStocksPrices {
	rsp.from = date
	rsp.fromSet = true
	return rsp
}

// To sets the inclusive end date filter in YYYY-MM-DD format (for example, "2025-12-31").
// If date is empty, malformed or earlier than [RequestStocksPrices.From],
// [RequestStocksPrices.Do] returns an error that wraps [ErrInvalidArgument].
func (rsp RequestStocksPrices) To(date string) RequestStocksPrices {
	rsp.to = date
	rsp.toSet = true
	return rsp
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsp RequestStocksPrices) Page(page int) RequestStocksPrices {
	rsp.page = page
	return rsp
}

// PageSize sets the number of daily price rows per page, from 1 through 1000.
// When unset, the default is 100 for [RequestStocksPrices.Do] and 1000 for [RequestStocksPrices.Iter].
func (rsp RequestStocksPrices) PageSize(pageSize int) RequestStocksPrices {
	rsp.pageSize = pageSize
	rsp.pageSizeSet = true
	return rsp
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsp RequestStocksPrices) Exchange(exchange string) RequestStocksPrices {
	rsp.exchange = exchange
	rsp.exchangeSet = true
	return rsp
}

// queryBuilder validates price history parameters and encodes them as URL query values.
func (rsp RequestStocksPrices) queryBuilder() (url.Values, error) {
	if err := validatePage(rsp.page, "RequestStocksPrices"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsp.pageSize, minStocksPricesPageSize, maxStocksPricesPageSize, "RequestStocksPrices", "page_size"); err != nil {
		return nil, err
	}
	from, to, err := validateDateRange(rsp.from, rsp.fromSet, rsp.to, rsp.toSet, "RequestStocksPrices")
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rsp.page))
	params.Set("page_size", strconv.Itoa(rsp.pageSize))
	if from != "" {
		params.Set("from", from)
	}
	if to != "" {
		params.Set("to", to)
	}
	if rsp.exchangeSet {
		exchange, err := validateAllowed(rsp.exchange, allowedExchanges, "RequestStocksPrices", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/prices for one page of results.
// If ctx is nil, rsp was not constructed with [StocksService.Prices] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsp RequestStocksPrices) Do(ctx context.Context) (*Page[DailyPricePoint], error) {
	if rsp.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksPrices must be created with Client.Stocks.Prices", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsp.ticker, "RequestStocksPrices", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsp.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[DailyPricePoint]
	if err := rsp.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/prices", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [DailyPricePoint] rows across pages starting
// from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksPrices.PageSize] is unset, Iter defaults to 1000 results per page.
// Validation, API and response-size errors match [RequestStocksPrices.Do].
func (rsp RequestStocksPrices) Iter(ctx context.Context) iter.Seq2[DailyPricePoint, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsp.pageSizeSet {
		rsp = rsp.PageSize(maxStocksPricesPageSize)
	}
	return iterPages(ctx, rsp.page, func(ctx context.Context, page int) (*Page[DailyPricePoint], error) {
		return rsp.Page(page).Do(ctx)
	})
}

// All fetches all matching [DailyPricePoint] rows sequentially from page 1 at 1000 results per page.
// All overrides chained [RequestStocksPrices.Page] and [RequestStocksPrices.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For long histories, early termination or page-level checkpointing, use [RequestStocksPrices.Iter]
// or [RequestStocksPrices.Page] with [RequestStocksPrices.Do].
func (rsp RequestStocksPrices) All(ctx context.Context) ([]DailyPricePoint, error) {
	return collectAll(rsp.Page(defaultPage).PageSize(maxStocksPricesPageSize).Iter(ctx))
}
