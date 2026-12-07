package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/technical-indicators query parameters.
const (
	defaultStocksTechnicalIndicatorsSMAPeriod = 20
	minStocksTechnicalIndicatorsSMAPeriod     = 2
	maxStocksTechnicalIndicatorsSMAPeriod     = 200

	defaultStocksTechnicalIndicatorsEMAPeriod = 20
	minStocksTechnicalIndicatorsEMAPeriod     = 2
	maxStocksTechnicalIndicatorsEMAPeriod     = 200

	defaultStocksTechnicalIndicatorsRSIPeriod = 14
	minStocksTechnicalIndicatorsRSIPeriod     = 2
	maxStocksTechnicalIndicatorsRSIPeriod     = 100

	defaultStocksTechnicalIndicatorsPageSize = 100
	minStocksTechnicalIndicatorsPageSize     = 1
	maxStocksTechnicalIndicatorsPageSize     = 1000
)

// RequestStocksTechnicalIndicators builds a request for GET /v1/stocks/{ticker}/technical-indicators.
// A zero-value RequestStocksTechnicalIndicators is not usable.
// Construct a RequestStocksTechnicalIndicators with [StocksService.TechnicalIndicators] and send it
// with [RequestStocksTechnicalIndicators.Do], [RequestStocksTechnicalIndicators.Iter] or
// [RequestStocksTechnicalIndicators.All].
// RequestStocksTechnicalIndicators is safe for concurrent use by multiple goroutines.
type RequestStocksTechnicalIndicators struct {
	client      *Client
	ticker      string
	from        string
	fromSet     bool
	to          string
	toSet       bool
	smaPeriod   int
	emaPeriod   int
	rsiPeriod   int
	page        int
	pageSize    int
	pageSizeSet bool
	exchange    string
	exchangeSet bool
}

// TechnicalIndicators builds a [RequestStocksTechnicalIndicators] for daily SMA, EMA, RSI and MACD
// values of a stock, ordered most recent trading day first.
// The API computes indicator values on read from daily closing prices.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksTechnicalIndicators.Do], [RequestStocksTechnicalIndicators.Iter] or
// [RequestStocksTechnicalIndicators.All] to fetch results.
func (ss *StocksService) TechnicalIndicators(ticker string) RequestStocksTechnicalIndicators {
	return RequestStocksTechnicalIndicators{
		client:    ss.getClient(),
		ticker:    ticker,
		smaPeriod: defaultStocksTechnicalIndicatorsSMAPeriod,
		emaPeriod: defaultStocksTechnicalIndicatorsEMAPeriod,
		rsiPeriod: defaultStocksTechnicalIndicatorsRSIPeriod,
		page:      defaultPage,
		pageSize:  defaultStocksTechnicalIndicatorsPageSize,
	}
}

// From sets the inclusive start date filter in YYYY-MM-DD format (for example, "2025-01-01").
// If date is empty or malformed, [RequestStocksTechnicalIndicators.Do] returns an error that wraps [ErrInvalidArgument].
func (rsti RequestStocksTechnicalIndicators) From(date string) RequestStocksTechnicalIndicators {
	rsti.from = date
	rsti.fromSet = true
	return rsti
}

// To sets the inclusive end date filter in YYYY-MM-DD format (for example, "2025-12-31").
// If date is empty, malformed or earlier than [RequestStocksTechnicalIndicators.From],
// [RequestStocksTechnicalIndicators.Do] returns an error that wraps [ErrInvalidArgument].
func (rsti RequestStocksTechnicalIndicators) To(date string) RequestStocksTechnicalIndicators {
	rsti.to = date
	rsti.toSet = true
	return rsti
}

// SMAPeriod sets the lookback window for the simple moving average, from 2 through 200.
// The default is 20.
func (rsti RequestStocksTechnicalIndicators) SMAPeriod(period int) RequestStocksTechnicalIndicators {
	rsti.smaPeriod = period
	return rsti
}

// EMAPeriod sets the lookback window for the exponential moving average, from 2 through 200.
// The default is 20.
func (rsti RequestStocksTechnicalIndicators) EMAPeriod(period int) RequestStocksTechnicalIndicators {
	rsti.emaPeriod = period
	return rsti
}

// RSIPeriod sets the lookback window for RSI with Wilder smoothing, from 2 through 100.
// The default is 14.
func (rsti RequestStocksTechnicalIndicators) RSIPeriod(period int) RequestStocksTechnicalIndicators {
	rsti.rsiPeriod = period
	return rsti
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsti RequestStocksTechnicalIndicators) Page(page int) RequestStocksTechnicalIndicators {
	rsti.page = page
	return rsti
}

// PageSize sets the number of daily indicator rows per page, from 1 through 1000.
// When unset, the default is 100 for [RequestStocksTechnicalIndicators.Do] and 1000 for
// [RequestStocksTechnicalIndicators.Iter].
func (rsti RequestStocksTechnicalIndicators) PageSize(pageSize int) RequestStocksTechnicalIndicators {
	rsti.pageSize = pageSize
	rsti.pageSizeSet = true
	return rsti
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsti RequestStocksTechnicalIndicators) Exchange(exchange string) RequestStocksTechnicalIndicators {
	rsti.exchange = exchange
	rsti.exchangeSet = true
	return rsti
}

// queryBuilder validates technical-indicator parameters and encodes them as URL query values.
func (rsti RequestStocksTechnicalIndicators) queryBuilder() (url.Values, error) {
	if err := validateLimit(rsti.smaPeriod, minStocksTechnicalIndicatorsSMAPeriod, maxStocksTechnicalIndicatorsSMAPeriod, "RequestStocksTechnicalIndicators", "sma_period"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsti.emaPeriod, minStocksTechnicalIndicatorsEMAPeriod, maxStocksTechnicalIndicatorsEMAPeriod, "RequestStocksTechnicalIndicators", "ema_period"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsti.rsiPeriod, minStocksTechnicalIndicatorsRSIPeriod, maxStocksTechnicalIndicatorsRSIPeriod, "RequestStocksTechnicalIndicators", "rsi_period"); err != nil {
		return nil, err
	}
	if err := validatePage(rsti.page, "RequestStocksTechnicalIndicators"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsti.pageSize, minStocksTechnicalIndicatorsPageSize, maxStocksTechnicalIndicatorsPageSize, "RequestStocksTechnicalIndicators", "page_size"); err != nil {
		return nil, err
	}
	from, to, err := validateDateRange(rsti.from, rsti.fromSet, rsti.to, rsti.toSet, "RequestStocksTechnicalIndicators")
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("sma_period", strconv.Itoa(rsti.smaPeriod))
	params.Set("ema_period", strconv.Itoa(rsti.emaPeriod))
	params.Set("rsi_period", strconv.Itoa(rsti.rsiPeriod))
	params.Set("page", strconv.Itoa(rsti.page))
	params.Set("page_size", strconv.Itoa(rsti.pageSize))
	if from != "" {
		params.Set("from", from)
	}
	if to != "" {
		params.Set("to", to)
	}
	if rsti.exchangeSet {
		exchange, err := validateAllowed(rsti.exchange, allowedExchanges, "RequestStocksTechnicalIndicators", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/technical-indicators for one page of results.
// If ctx is nil, rsti was not constructed with [StocksService.TechnicalIndicators] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsti RequestStocksTechnicalIndicators) Do(ctx context.Context) (*Page[TechnicalIndicatorPoint], error) {
	if rsti.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksTechnicalIndicators must be created with Client.Stocks.TechnicalIndicators", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsti.ticker, "RequestStocksTechnicalIndicators", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsti.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[TechnicalIndicatorPoint]
	if err := rsti.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/technical-indicators", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [TechnicalIndicatorPoint] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksTechnicalIndicators.PageSize] is unset, Iter defaults to 1000 results per page.
// Validation, API and response-size errors match [RequestStocksTechnicalIndicators.Do].
func (rsti RequestStocksTechnicalIndicators) Iter(ctx context.Context) iter.Seq2[TechnicalIndicatorPoint, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsti.pageSizeSet {
		rsti = rsti.PageSize(maxStocksTechnicalIndicatorsPageSize)
	}
	return iterPages(ctx, rsti.page, func(ctx context.Context, page int) (*Page[TechnicalIndicatorPoint], error) {
		return rsti.Page(page).Do(ctx)
	})
}

// All fetches all matching [TechnicalIndicatorPoint] rows sequentially from page 1 at 1000 results per page.
// All overrides chained [RequestStocksTechnicalIndicators.Page] and
// [RequestStocksTechnicalIndicators.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For long histories, early termination or page-level checkpointing, use
// [RequestStocksTechnicalIndicators.Iter] or [RequestStocksTechnicalIndicators.Page] with
// [RequestStocksTechnicalIndicators.Do].
func (rsti RequestStocksTechnicalIndicators) All(ctx context.Context) ([]TechnicalIndicatorPoint, error) {
	return collectAll(rsti.Page(defaultPage).PageSize(maxStocksTechnicalIndicatorsPageSize).Iter(ctx))
}
