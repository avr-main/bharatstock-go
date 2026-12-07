package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/shareholding query parameters.
const (
	defaultStocksShareholdingPageSize = 20
	minStocksShareholdingPageSize     = 1
	maxStocksShareholdingPageSize     = 100
)

// RequestStocksShareholding builds a request for GET /v1/stocks/{ticker}/shareholding.
// A zero-value RequestStocksShareholding is not usable.
// Construct a RequestStocksShareholding with [StocksService.Shareholding] and send it with
// [RequestStocksShareholding.Do], [RequestStocksShareholding.Iter] or
// [RequestStocksShareholding.All].
// RequestStocksShareholding is safe for concurrent use by multiple goroutines.
type RequestStocksShareholding struct {
	client      *Client
	ticker      string
	page        int
	pageSize    int
	pageSizeSet bool
	exchange    string
	exchangeSet bool
}

// Shareholding builds a [RequestStocksShareholding] for quarterly shareholding patterns of a stock,
// ordered most recent quarter first.
// Results include promoter, public, employee-trust, FII, DII, mutual-fund and individual
// breakdowns when reported.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksShareholding.Do], [RequestStocksShareholding.Iter] or
// [RequestStocksShareholding.All] to fetch results.
func (ss *StocksService) Shareholding(ticker string) RequestStocksShareholding {
	return RequestStocksShareholding{
		client:   ss.getClient(),
		ticker:   ticker,
		page:     defaultPage,
		pageSize: defaultStocksShareholdingPageSize,
	}
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rss RequestStocksShareholding) Page(page int) RequestStocksShareholding {
	rss.page = page
	return rss
}

// PageSize sets the number of quarterly records per page, from 1 through 100.
// When unset, the default is 20 for [RequestStocksShareholding.Do] and 100 for
// [RequestStocksShareholding.Iter].
func (rss RequestStocksShareholding) PageSize(pageSize int) RequestStocksShareholding {
	rss.pageSize = pageSize
	rss.pageSizeSet = true
	return rss
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rss RequestStocksShareholding) Exchange(exchange string) RequestStocksShareholding {
	rss.exchange = exchange
	rss.exchangeSet = true
	return rss
}

// queryBuilder validates shareholding parameters and encodes them as URL query values.
func (rss RequestStocksShareholding) queryBuilder() (url.Values, error) {
	if err := validatePage(rss.page, "RequestStocksShareholding"); err != nil {
		return nil, err
	}
	if err := validateLimit(rss.pageSize, minStocksShareholdingPageSize, maxStocksShareholdingPageSize, "RequestStocksShareholding", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rss.page))
	params.Set("page_size", strconv.Itoa(rss.pageSize))
	if rss.exchangeSet {
		exchange, err := validateAllowed(rss.exchange, allowedExchanges, "RequestStocksShareholding", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/shareholding for one page of results.
// If ctx is nil, rss was not constructed with [StocksService.Shareholding] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rss RequestStocksShareholding) Do(ctx context.Context) (*Page[ShareholdingPatternItem], error) {
	if rss.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksShareholding must be created with Client.Stocks.Shareholding", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rss.ticker, "RequestStocksShareholding", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rss.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[ShareholdingPatternItem]
	if err := rss.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/shareholding", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [ShareholdingPatternItem] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksShareholding.PageSize] is unset, Iter defaults to 100 results per page.
// Validation, API and response-size errors match [RequestStocksShareholding.Do].
func (rss RequestStocksShareholding) Iter(ctx context.Context) iter.Seq2[ShareholdingPatternItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rss.pageSizeSet {
		rss = rss.PageSize(maxStocksShareholdingPageSize)
	}
	return iterPages(ctx, rss.page, func(ctx context.Context, page int) (*Page[ShareholdingPatternItem], error) {
		return rss.Page(page).Do(ctx)
	})
}

// All fetches all matching [ShareholdingPatternItem] rows sequentially from page 1 at 100 results per page.
// All overrides chained [RequestStocksShareholding.Page] and [RequestStocksShareholding.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksShareholding.Iter]
// or [RequestStocksShareholding.Page] with [RequestStocksShareholding.Do].
func (rss RequestStocksShareholding) All(ctx context.Context) ([]ShareholdingPatternItem, error) {
	return collectAll(rss.Page(defaultPage).PageSize(maxStocksShareholdingPageSize).Iter(ctx))
}
