package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/mf-holdings query parameters.
const (
	defaultStocksMFHoldingsPageSize = 20
	minStocksMFHoldingsPageSize     = 1
	maxStocksMFHoldingsPageSize     = 100
)

// RequestStocksMFHoldings builds a request for GET /v1/stocks/{ticker}/mf-holdings.
// A zero-value RequestStocksMFHoldings is not usable.
// Construct a RequestStocksMFHoldings with [StocksService.MFHoldings] and send it with
// [RequestStocksMFHoldings.Do], [RequestStocksMFHoldings.Iter] or [RequestStocksMFHoldings.All].
// RequestStocksMFHoldings is safe for concurrent use by multiple goroutines.
type RequestStocksMFHoldings struct {
	client      *Client
	ticker      string
	page        int
	pageSize    int
	pageSizeSet bool
	month       string
	monthSet    bool
	exchange    string
	exchangeSet bool
}

// MFHoldings builds a [RequestStocksMFHoldings] for mutual fund schemes holding a stock,
// including position size and month-over-month quantity change.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// When [RequestStocksMFHoldings.Month] is unset, results use the latest available disclosure month.
// Call [RequestStocksMFHoldings.Do], [RequestStocksMFHoldings.Iter] or
// [RequestStocksMFHoldings.All] to fetch results.
func (ss *StocksService) MFHoldings(ticker string) RequestStocksMFHoldings {
	return RequestStocksMFHoldings{
		client:   ss.getClient(),
		ticker:   ticker,
		page:     defaultPage,
		pageSize: defaultStocksMFHoldingsPageSize,
	}
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsmfh RequestStocksMFHoldings) Page(page int) RequestStocksMFHoldings {
	rsmfh.page = page
	return rsmfh
}

// PageSize sets the number of holdings per page, from 1 through 100.
// When unset, the default is 20 for [RequestStocksMFHoldings.Do] and 100 for
// [RequestStocksMFHoldings.Iter].
func (rsmfh RequestStocksMFHoldings) PageSize(pageSize int) RequestStocksMFHoldings {
	rsmfh.pageSize = pageSize
	rsmfh.pageSizeSet = true
	return rsmfh
}

// Month filters holdings to one portfolio disclosure month in YYYY-MM format (for example, "2026-07").
// When omitted, results use the latest available month.
// If month is empty or malformed, [RequestStocksMFHoldings.Do] returns an error that wraps [ErrInvalidArgument].
func (rsmfh RequestStocksMFHoldings) Month(month string) RequestStocksMFHoldings {
	rsmfh.month = month
	rsmfh.monthSet = true
	return rsmfh
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsmfh RequestStocksMFHoldings) Exchange(exchange string) RequestStocksMFHoldings {
	rsmfh.exchange = exchange
	rsmfh.exchangeSet = true
	return rsmfh
}

// queryBuilder validates mutual fund holding parameters and encodes them as URL query values.
func (rsmfh RequestStocksMFHoldings) queryBuilder() (url.Values, error) {
	if err := validatePage(rsmfh.page, "RequestStocksMFHoldings"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsmfh.pageSize, minStocksMFHoldingsPageSize, maxStocksMFHoldingsPageSize, "RequestStocksMFHoldings", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rsmfh.page))
	params.Set("page_size", strconv.Itoa(rsmfh.pageSize))
	if rsmfh.monthSet {
		month, err := validateMonth(rsmfh.month, "RequestStocksMFHoldings", "month")
		if err != nil {
			return nil, err
		}
		params.Set("month", month)
	}
	if rsmfh.exchangeSet {
		exchange, err := validateAllowed(rsmfh.exchange, allowedExchanges, "RequestStocksMFHoldings", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/mf-holdings for one page of results.
// If ctx is nil, rsmfh was not constructed with [StocksService.MFHoldings] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsmfh RequestStocksMFHoldings) Do(ctx context.Context) (*Page[MFHoldingItem], error) {
	if rsmfh.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksMFHoldings must be created with Client.Stocks.MFHoldings", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsmfh.ticker, "RequestStocksMFHoldings", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsmfh.queryBuilder()
	if err != nil {
		return nil, err
	}
	var holdings Page[MFHoldingItem]
	if err := rsmfh.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/mf-holdings", params, true, &holdings); err != nil {
		return nil, err
	}
	return &holdings, nil
}

// Iter returns an iterator that lazily fetches matching [MFHoldingItem] rows across pages starting
// from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksMFHoldings.PageSize] is unset, Iter defaults to 100 results per page.
// Validation, API and response-size errors match [RequestStocksMFHoldings.Do].
func (rsmfh RequestStocksMFHoldings) Iter(ctx context.Context) iter.Seq2[MFHoldingItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsmfh.pageSizeSet {
		rsmfh = rsmfh.PageSize(maxStocksMFHoldingsPageSize)
	}
	return iterPages(ctx, rsmfh.page, func(ctx context.Context, page int) (*Page[MFHoldingItem], error) {
		return rsmfh.Page(page).Do(ctx)
	})
}

// All fetches all matching [MFHoldingItem] rows sequentially from page 1 at 100 results per page.
// All overrides chained [RequestStocksMFHoldings.Page] and [RequestStocksMFHoldings.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksMFHoldings.Iter]
// or [RequestStocksMFHoldings.Page] with [RequestStocksMFHoldings.Do].
func (rsmfh RequestStocksMFHoldings) All(ctx context.Context) ([]MFHoldingItem, error) {
	return collectAll(rsmfh.Page(defaultPage).PageSize(maxStocksMFHoldingsPageSize).Iter(ctx))
}
