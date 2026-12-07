package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/block-deals query parameters.
const (
	defaultStocksBlockDealsPageSize = 50
	minStocksBlockDealsPageSize     = 1
	maxStocksBlockDealsPageSize     = 200
)

// RequestStocksBlockDeals builds a request for GET /v1/stocks/{ticker}/block-deals.
// A zero-value RequestStocksBlockDeals is not usable.
// Construct a RequestStocksBlockDeals with [StocksService.BlockDeals] and send it with
// [RequestStocksBlockDeals.Do], [RequestStocksBlockDeals.Iter] or [RequestStocksBlockDeals.All].
// RequestStocksBlockDeals is safe for concurrent use by multiple goroutines.
type RequestStocksBlockDeals struct {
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

// BlockDeals builds a [RequestStocksBlockDeals] for block deals of a stock, ordered most recent first.
// ticker accepts an exchange symbol (for example, "TCS") or an ISIN.
// Call [RequestStocksBlockDeals.Do], [RequestStocksBlockDeals.Iter] or [RequestStocksBlockDeals.All]
// to fetch results.
func (ss *StocksService) BlockDeals(ticker string) RequestStocksBlockDeals {
	return RequestStocksBlockDeals{
		client:   ss.getClient(),
		ticker:   ticker,
		page:     defaultPage,
		pageSize: defaultStocksBlockDealsPageSize,
	}
}

// BuySell filters deals by trade side ("BUY" or "SELL", case-insensitive).
// When omitted, results include BUY and SELL deals.
func (rsbd RequestStocksBlockDeals) BuySell(side string) RequestStocksBlockDeals {
	rsbd.buySell = side
	rsbd.buySellSet = true
	return rsbd
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsbd RequestStocksBlockDeals) Page(page int) RequestStocksBlockDeals {
	rsbd.page = page
	return rsbd
}

// PageSize sets the number of deals per page, from 1 through 200.
// When unset, the default is 50 for [RequestStocksBlockDeals.Do] and 200 for [RequestStocksBlockDeals.Iter].
func (rsbd RequestStocksBlockDeals) PageSize(pageSize int) RequestStocksBlockDeals {
	rsbd.pageSize = pageSize
	rsbd.pageSizeSet = true
	return rsbd
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsbd RequestStocksBlockDeals) Exchange(exchange string) RequestStocksBlockDeals {
	rsbd.exchange = exchange
	rsbd.exchangeSet = true
	return rsbd
}

// queryBuilder validates block-deal parameters and encodes them as URL query values.
func (rsbd RequestStocksBlockDeals) queryBuilder() (url.Values, error) {
	if err := validatePage(rsbd.page, "RequestStocksBlockDeals"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsbd.pageSize, minStocksBlockDealsPageSize, maxStocksBlockDealsPageSize, "RequestStocksBlockDeals", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rsbd.page))
	params.Set("page_size", strconv.Itoa(rsbd.pageSize))
	if rsbd.buySellSet {
		buySell, err := validateAllowed(rsbd.buySell, allowedBuySell, "RequestStocksBlockDeals", "buy_sell")
		if err != nil {
			return nil, err
		}
		params.Set("buy_sell", buySell)
	}
	if rsbd.exchangeSet {
		exchange, err := validateAllowed(rsbd.exchange, allowedExchanges, "RequestStocksBlockDeals", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/block-deals for one page of results.
// If ctx is nil, rsbd was not constructed with [StocksService.BlockDeals] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsbd RequestStocksBlockDeals) Do(ctx context.Context) (*Page[DealItem], error) {
	if rsbd.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksBlockDeals must be created with Client.Stocks.BlockDeals", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsbd.ticker, "RequestStocksBlockDeals", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsbd.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[DealItem]
	if err := rsbd.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/block-deals", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [DealItem] rows across pages starting from
// the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksBlockDeals.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestStocksBlockDeals.Do].
func (rsbd RequestStocksBlockDeals) Iter(ctx context.Context) iter.Seq2[DealItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsbd.pageSizeSet {
		rsbd = rsbd.PageSize(maxStocksBlockDealsPageSize)
	}
	return iterPages(ctx, rsbd.page, func(ctx context.Context, page int) (*Page[DealItem], error) {
		return rsbd.Page(page).Do(ctx)
	})
}

// All fetches all matching [DealItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestStocksBlockDeals.Page] and [RequestStocksBlockDeals.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksBlockDeals.Iter]
// or [RequestStocksBlockDeals.Page] with [RequestStocksBlockDeals.Do].
func (rsbd RequestStocksBlockDeals) All(ctx context.Context) ([]DealItem, error) {
	return collectAll(rsbd.Page(defaultPage).PageSize(maxStocksBlockDealsPageSize).Iter(ctx))
}
