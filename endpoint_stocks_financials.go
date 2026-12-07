package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/financials query parameters.
const (
	defaultStocksFinancialsPeriodType = "quarterly"
	defaultStocksFinancialsPageSize   = 20
	minStocksFinancialsPageSize       = 1
	maxStocksFinancialsPageSize       = 100
)

// RequestStocksFinancials builds a request for GET /v1/stocks/{ticker}/financials.
// A zero-value RequestStocksFinancials is not usable.
// Construct a RequestStocksFinancials with [StocksService.Financials] and send it with
// [RequestStocksFinancials.Do], [RequestStocksFinancials.Iter] or [RequestStocksFinancials.All].
// RequestStocksFinancials is safe for concurrent use by multiple goroutines.
type RequestStocksFinancials struct {
	client            *Client
	ticker            string
	periodType        string
	page              int
	pageSize          int
	pageSizeSet       bool
	exchange          string
	exchangeSet       bool
	asOf              string
	asOfSet           bool
	includeUndated    bool
	includeUndatedSet bool
}

// Financials builds a [RequestStocksFinancials] for quarterly or annual financial statements of a
// stock, ordered most recent period first.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksFinancials.Do], [RequestStocksFinancials.Iter] or [RequestStocksFinancials.All]
// to fetch results.
func (ss *StocksService) Financials(ticker string) RequestStocksFinancials {
	return RequestStocksFinancials{
		client:     ss.getClient(),
		ticker:     ticker,
		periodType: defaultStocksFinancialsPeriodType,
		page:       defaultPage,
		pageSize:   defaultStocksFinancialsPageSize,
	}
}

// PeriodType selects the reporting cadence ("quarterly" or "annual", case-insensitive).
// The default is "quarterly".
func (rsf RequestStocksFinancials) PeriodType(periodType string) RequestStocksFinancials {
	rsf.periodType = periodType
	return rsf
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsf RequestStocksFinancials) Page(page int) RequestStocksFinancials {
	rsf.page = page
	return rsf
}

// PageSize sets the number of financial periods per page, from 1 through 100.
// When unset, the default is 20 for [RequestStocksFinancials.Do] and 100 for [RequestStocksFinancials.Iter].
func (rsf RequestStocksFinancials) PageSize(pageSize int) RequestStocksFinancials {
	rsf.pageSize = pageSize
	rsf.pageSizeSet = true
	return rsf
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsf RequestStocksFinancials) Exchange(exchange string) RequestStocksFinancials {
	rsf.exchange = exchange
	rsf.exchangeSet = true
	return rsf
}

// AsOf enables point-in-time filtering with a YYYY-MM-DD cutoff date.
// Results include only periods filed with the exchange on or before date.
// Point-in-time filtering requires the Developer plan or higher, and lower plans receive HTTP 403 ([ErrForbidden]).
// If date is empty or malformed, [RequestStocksFinancials.Do] returns an error that wraps [ErrInvalidArgument].
func (rsf RequestStocksFinancials) AsOf(date string) RequestStocksFinancials {
	rsf.asOf = date
	rsf.asOfSet = true
	return rsf
}

// IncludeUndated controls whether point-in-time queries include periods without a known filing date.
// The default is false.
// When [RequestStocksFinancials.AsOf] is unset, the API ignores IncludeUndated.
func (rsf RequestStocksFinancials) IncludeUndated(include bool) RequestStocksFinancials {
	rsf.includeUndated = include
	rsf.includeUndatedSet = true
	return rsf
}

// queryBuilder validates financials parameters and encodes them as URL query values.
func (rsf RequestStocksFinancials) queryBuilder() (url.Values, error) {
	periodType, err := validateAllowed(rsf.periodType, allowedPeriodTypes, "RequestStocksFinancials", "period_type")
	if err != nil {
		return nil, err
	}
	if err := validatePage(rsf.page, "RequestStocksFinancials"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsf.pageSize, minStocksFinancialsPageSize, maxStocksFinancialsPageSize, "RequestStocksFinancials", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("period_type", periodType)
	params.Set("page", strconv.Itoa(rsf.page))
	params.Set("page_size", strconv.Itoa(rsf.pageSize))
	if rsf.exchangeSet {
		exchange, err := validateAllowed(rsf.exchange, allowedExchanges, "RequestStocksFinancials", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	if rsf.asOfSet {
		asOf, err := validateDate(rsf.asOf, "RequestStocksFinancials", "as_of")
		if err != nil {
			return nil, err
		}
		params.Set("as_of", asOf)
	}
	if rsf.includeUndatedSet {
		params.Set("include_undated", strconv.FormatBool(rsf.includeUndated))
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/financials for one page of results.
// If ctx is nil, rsf was not constructed with [StocksService.Financials] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsf RequestStocksFinancials) Do(ctx context.Context) (*Page[FinancialPeriod], error) {
	if rsf.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksFinancials must be created with Client.Stocks.Financials", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsf.ticker, "RequestStocksFinancials", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsf.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[FinancialPeriod]
	if err := rsf.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/financials", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [FinancialPeriod] rows across pages starting
// from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksFinancials.PageSize] is unset, Iter defaults to 100 results per page.
// Validation, API and response-size errors match [RequestStocksFinancials.Do].
func (rsf RequestStocksFinancials) Iter(ctx context.Context) iter.Seq2[FinancialPeriod, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsf.pageSizeSet {
		rsf = rsf.PageSize(maxStocksFinancialsPageSize)
	}
	return iterPages(ctx, rsf.page, func(ctx context.Context, page int) (*Page[FinancialPeriod], error) {
		return rsf.Page(page).Do(ctx)
	})
}

// All fetches all matching [FinancialPeriod] rows sequentially from page 1 at 100 results per page.
// All overrides chained [RequestStocksFinancials.Page] and [RequestStocksFinancials.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksFinancials.Iter]
// or [RequestStocksFinancials.Page] with [RequestStocksFinancials.Do].
func (rsf RequestStocksFinancials) All(ctx context.Context) ([]FinancialPeriod, error) {
	return collectAll(rsf.Page(defaultPage).PageSize(maxStocksFinancialsPageSize).Iter(ctx))
}
