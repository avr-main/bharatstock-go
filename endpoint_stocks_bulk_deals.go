package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/bulk-deals query parameters.
const (
	defaultStocksBulkDealsPageSize = 50
	minStocksBulkDealsPageSize     = 1
	maxStocksBulkDealsPageSize     = 200
)

// RequestStocksBulkDeals builds a request for GET /v1/stocks/{ticker}/bulk-deals.
// A zero-value RequestStocksBulkDeals is not usable.
// Construct a RequestStocksBulkDeals with [StocksService.BulkDeals] and send it with
// [RequestStocksBulkDeals.Do], [RequestStocksBulkDeals.Iter] or [RequestStocksBulkDeals.All].
// RequestStocksBulkDeals is safe for concurrent use by multiple goroutines.
type RequestStocksBulkDeals struct {
	client      *Client
	ticker      string
	buySell     string
	buySellSet  bool
	page        int
	pageSize    int
	pageSizeSet bool
	exchange    string
	exchangeSet bool
}

// BulkDeals builds a [RequestStocksBulkDeals] for bulk deals of a stock (single-day trades larger
// than 0.5% of listed equity), ordered most recent first.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksBulkDeals.Do], [RequestStocksBulkDeals.Iter] or [RequestStocksBulkDeals.All]
// to fetch results.
func (ss *StocksService) BulkDeals(ticker string) RequestStocksBulkDeals {
	return RequestStocksBulkDeals{
		client:   ss.getClient(),
		ticker:   ticker,
		page:     defaultPage,
		pageSize: defaultStocksBulkDealsPageSize,
	}
}

// BuySell filters deals by trade side ("BUY" or "SELL", case-insensitive).
// When omitted, results include BUY and SELL deals.
func (rsbd RequestStocksBulkDeals) BuySell(side string) RequestStocksBulkDeals {
	rsbd.buySell = side
	rsbd.buySellSet = true
	return rsbd
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsbd RequestStocksBulkDeals) Page(page int) RequestStocksBulkDeals {
	rsbd.page = page
	return rsbd
}

// PageSize sets the number of deals per page, from 1 through 200.
// When unset, the default is 50 for [RequestStocksBulkDeals.Do] and 200 for [RequestStocksBulkDeals.Iter].
func (rsbd RequestStocksBulkDeals) PageSize(pageSize int) RequestStocksBulkDeals {
	rsbd.pageSize = pageSize
	rsbd.pageSizeSet = true
	return rsbd
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsbd RequestStocksBulkDeals) Exchange(exchange string) RequestStocksBulkDeals {
	rsbd.exchange = exchange
	rsbd.exchangeSet = true
	return rsbd
}

// queryBuilder validates bulk-deal parameters and encodes them as URL query values.
func (rsbd RequestStocksBulkDeals) queryBuilder() (url.Values, error) {
	if err := validatePage(rsbd.page, "RequestStocksBulkDeals"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsbd.pageSize, minStocksBulkDealsPageSize, maxStocksBulkDealsPageSize, "RequestStocksBulkDeals", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rsbd.page))
	params.Set("page_size", strconv.Itoa(rsbd.pageSize))
	if rsbd.buySellSet {
		buySell, err := validateAllowed(rsbd.buySell, allowedBuySell, "RequestStocksBulkDeals", "buy_sell")
		if err != nil {
			return nil, err
		}
		params.Set("buy_sell", buySell)
	}
	if rsbd.exchangeSet {
		exchange, err := validateAllowed(rsbd.exchange, allowedExchanges, "RequestStocksBulkDeals", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/bulk-deals for one page of results.
// If ctx is nil, rsbd was not constructed with [StocksService.BulkDeals] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsbd RequestStocksBulkDeals) Do(ctx context.Context) (*Page[DealItem], error) {
	if rsbd.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksBulkDeals must be created with Client.Stocks.BulkDeals", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsbd.ticker, "RequestStocksBulkDeals", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsbd.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[DealItem]
	if err := rsbd.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/bulk-deals", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [DealItem] rows across pages starting from
// the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksBulkDeals.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestStocksBulkDeals.Do].
func (rsbd RequestStocksBulkDeals) Iter(ctx context.Context) iter.Seq2[DealItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsbd.pageSizeSet {
		rsbd = rsbd.PageSize(maxStocksBulkDealsPageSize)
	}
	return iterPages(ctx, rsbd.page, func(ctx context.Context, page int) (*Page[DealItem], error) {
		return rsbd.Page(page).Do(ctx)
	})
}

// All fetches all matching [DealItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestStocksBulkDeals.Page] and [RequestStocksBulkDeals.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksBulkDeals.Iter]
// or [RequestStocksBulkDeals.Page] with [RequestStocksBulkDeals.Do].
func (rsbd RequestStocksBulkDeals) All(ctx context.Context) ([]DealItem, error) {
	return collectAll(rsbd.Page(defaultPage).PageSize(maxStocksBulkDealsPageSize).Iter(ctx))
}
