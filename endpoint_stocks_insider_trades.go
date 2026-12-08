package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/insider-trades query parameters.
const (
	defaultStocksInsiderTradesPromotersOnly = false
	defaultStocksInsiderTradesPageSize      = 50
	minStocksInsiderTradesPageSize          = 1
	maxStocksInsiderTradesPageSize          = 200
)

// RequestStocksInsiderTrades builds a request for GET /v1/stocks/{ticker}/insider-trades.
// A zero-value RequestStocksInsiderTrades is not usable.
// Construct a RequestStocksInsiderTrades with [StocksService.InsiderTrades] and send it with
// [RequestStocksInsiderTrades.Do], [RequestStocksInsiderTrades.Iter] or
// [RequestStocksInsiderTrades.All].
// RequestStocksInsiderTrades is safe for concurrent use by multiple goroutines.
type RequestStocksInsiderTrades struct {
	client             *Client
	ticker             string
	transactionType    string
	transactionTypeSet bool
	promotersOnly      bool
	page               int
	pageSize           int
	pageSizeSet        bool
	exchange           string
	exchangeSet        bool
}

// InsiderTrades builds a [RequestStocksInsiderTrades] for SEBI PIT insider and promoter disclosures
// of a stock, ordered most recent intimation date first.
// ticker accepts an exchange symbol (for example, "BAJAJFINSV") or an ISIN.
// Call [RequestStocksInsiderTrades.Do], [RequestStocksInsiderTrades.Iter] or
// [RequestStocksInsiderTrades.All] to fetch results.
func (ss *StocksService) InsiderTrades(ticker string) RequestStocksInsiderTrades {
	return RequestStocksInsiderTrades{
		client:        ss.getClient(),
		ticker:        ticker,
		promotersOnly: defaultStocksInsiderTradesPromotersOnly,
		page:          defaultPage,
		pageSize:      defaultStocksInsiderTradesPageSize,
	}
}

// TransactionType filters disclosures by trade direction ("acquisition" or "disposal", case-insensitive).
// When omitted, results include acquisition and disposal disclosures.
func (rsit RequestStocksInsiderTrades) TransactionType(transactionType string) RequestStocksInsiderTrades {
	rsit.transactionType = transactionType
	rsit.transactionTypeSet = true
	return rsit
}

// PromotersOnly restricts results to promoter and promoter-group disclosures when true.
// The default is false.
func (rsit RequestStocksInsiderTrades) PromotersOnly(promotersOnly bool) RequestStocksInsiderTrades {
	rsit.promotersOnly = promotersOnly
	return rsit
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsit RequestStocksInsiderTrades) Page(page int) RequestStocksInsiderTrades {
	rsit.page = page
	return rsit
}

// PageSize sets the number of disclosures per page, from 1 through 200.
// When unset, the default is 50 for [RequestStocksInsiderTrades.Do] and 200 for
// [RequestStocksInsiderTrades.Iter].
func (rsit RequestStocksInsiderTrades) PageSize(pageSize int) RequestStocksInsiderTrades {
	rsit.pageSize = pageSize
	rsit.pageSizeSet = true
	return rsit
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsit RequestStocksInsiderTrades) Exchange(exchange string) RequestStocksInsiderTrades {
	rsit.exchange = exchange
	rsit.exchangeSet = true
	return rsit
}

// queryBuilder validates insider-trade parameters and encodes them as URL query values.
func (rsit RequestStocksInsiderTrades) queryBuilder() (url.Values, error) {
	if err := validatePage(rsit.page, "RequestStocksInsiderTrades"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsit.pageSize, minStocksInsiderTradesPageSize, maxStocksInsiderTradesPageSize, "RequestStocksInsiderTrades", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("promoters_only", strconv.FormatBool(rsit.promotersOnly))
	params.Set("page", strconv.Itoa(rsit.page))
	params.Set("page_size", strconv.Itoa(rsit.pageSize))
	if rsit.transactionTypeSet {
		txType, err := validateAllowed(rsit.transactionType, allowedTransactionTypes, "RequestStocksInsiderTrades", "transaction_type")
		if err != nil {
			return nil, err
		}
		params.Set("transaction_type", txType)
	}
	if rsit.exchangeSet {
		exchange, err := validateAllowed(rsit.exchange, allowedExchanges, "RequestStocksInsiderTrades", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/insider-trades for one page of results.
// If ctx is nil, rsit was not constructed with [StocksService.InsiderTrades] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsit RequestStocksInsiderTrades) Do(ctx context.Context) (*Page[InsiderTradeItem], error) {
	if rsit.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksInsiderTrades must be created with Client.Stocks.InsiderTrades", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsit.ticker, "RequestStocksInsiderTrades", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsit.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[InsiderTradeItem]
	if err := rsit.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/insider-trades", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [InsiderTradeItem] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksInsiderTrades.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestStocksInsiderTrades.Do].
func (rsit RequestStocksInsiderTrades) Iter(ctx context.Context) iter.Seq2[InsiderTradeItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsit.pageSizeSet {
		rsit = rsit.PageSize(maxStocksInsiderTradesPageSize)
	}
	return iterPages(ctx, rsit.page, func(ctx context.Context, page int) (*Page[InsiderTradeItem], error) {
		return rsit.Page(page).Do(ctx)
	})
}

// All fetches all matching [InsiderTradeItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestStocksInsiderTrades.Page] and [RequestStocksInsiderTrades.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksInsiderTrades.Iter]
// or [RequestStocksInsiderTrades.Page] with [RequestStocksInsiderTrades.Do].
func (rsit RequestStocksInsiderTrades) All(ctx context.Context) ([]InsiderTradeItem, error) {
	return collectAll(rsit.Page(defaultPage).PageSize(maxStocksInsiderTradesPageSize).Iter(ctx))
}
