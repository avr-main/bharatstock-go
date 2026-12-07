package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/insider-trades query parameters.
const (
	defaultDealsInsiderTradesPromotersOnly = false
	defaultDealsInsiderTradesPageSize      = 50
	minDealsInsiderTradesPageSize          = 1
	maxDealsInsiderTradesPageSize          = 200
)

// RequestDealsInsiderTrades builds a request for GET /v1/insider-trades.
// A zero-value RequestDealsInsiderTrades is not usable.
// Construct a RequestDealsInsiderTrades with [DealsService.InsiderTrades] and send it with
// [RequestDealsInsiderTrades.Do], [RequestDealsInsiderTrades.Iter] or
// [RequestDealsInsiderTrades.All].
// RequestDealsInsiderTrades is safe for concurrent use by multiple goroutines.
type RequestDealsInsiderTrades struct {
	client             *Client
	transactionType    string
	transactionTypeSet bool
	promotersOnly      bool
	page               int
	pageSize           int
	pageSizeSet        bool
}

// InsiderTrades builds a [RequestDealsInsiderTrades] for recent insider and promoter disclosures
// under SEBI PIT across all stocks, ordered most recent intimation date first.
// Call [RequestDealsInsiderTrades.Do], [RequestDealsInsiderTrades.Iter] or
// [RequestDealsInsiderTrades.All] to fetch results.
func (ds *DealsService) InsiderTrades() RequestDealsInsiderTrades {
	return RequestDealsInsiderTrades{
		client:        ds.getClient(),
		promotersOnly: defaultDealsInsiderTradesPromotersOnly,
		page:          defaultPage,
		pageSize:      defaultDealsInsiderTradesPageSize,
	}
}

// TransactionType filters disclosures by trade direction ("acquisition" or "disposal", case-insensitive).
// When omitted, results include acquisition and disposal disclosures.
func (rdit RequestDealsInsiderTrades) TransactionType(transactionType string) RequestDealsInsiderTrades {
	rdit.transactionType = transactionType
	rdit.transactionTypeSet = true
	return rdit
}

// PromotersOnly restricts results to promoter and promoter-group disclosures when true.
// The default is false.
func (rdit RequestDealsInsiderTrades) PromotersOnly(promotersOnly bool) RequestDealsInsiderTrades {
	rdit.promotersOnly = promotersOnly
	return rdit
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rdit RequestDealsInsiderTrades) Page(page int) RequestDealsInsiderTrades {
	rdit.page = page
	return rdit
}

// PageSize sets the number of disclosures per page, from 1 through 200.
// When unset, the default is 50 for [RequestDealsInsiderTrades.Do] and 200 for
// [RequestDealsInsiderTrades.Iter].
func (rdit RequestDealsInsiderTrades) PageSize(pageSize int) RequestDealsInsiderTrades {
	rdit.pageSize = pageSize
	rdit.pageSizeSet = true
	return rdit
}

// queryBuilder validates insider-trade parameters and encodes them as URL query values.
func (rdit RequestDealsInsiderTrades) queryBuilder() (url.Values, error) {
	if err := validatePage(rdit.page, "RequestDealsInsiderTrades"); err != nil {
		return nil, err
	}
	if err := validateLimit(rdit.pageSize, minDealsInsiderTradesPageSize, maxDealsInsiderTradesPageSize, "RequestDealsInsiderTrades", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("promoters_only", strconv.FormatBool(rdit.promotersOnly))
	params.Set("page", strconv.Itoa(rdit.page))
	params.Set("page_size", strconv.Itoa(rdit.pageSize))
	if rdit.transactionTypeSet {
		txType, err := validateAllowed(rdit.transactionType, allowedTransactionTypes, "RequestDealsInsiderTrades", "transaction_type")
		if err != nil {
			return nil, err
		}
		params.Set("transaction_type", txType)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/insider-trades for one page of results.
// If ctx is nil, rdit was not constructed with [DealsService.InsiderTrades] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rdit RequestDealsInsiderTrades) Do(ctx context.Context) (*Page[MarketInsiderTradeItem], error) {
	if rdit.client == nil {
		return nil, fmt.Errorf("%w: RequestDealsInsiderTrades must be created with Client.Deals.InsiderTrades", ErrInvalidArgument)
	}
	params, err := rdit.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[MarketInsiderTradeItem]
	if err := rdit.client.makeRequest(ctx, "/v1/insider-trades", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [MarketInsiderTradeItem] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestDealsInsiderTrades.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestDealsInsiderTrades.Do].
func (rdit RequestDealsInsiderTrades) Iter(ctx context.Context) iter.Seq2[MarketInsiderTradeItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rdit.pageSizeSet {
		rdit = rdit.PageSize(maxDealsInsiderTradesPageSize)
	}
	return iterPages(ctx, rdit.page, func(ctx context.Context, page int) (*Page[MarketInsiderTradeItem], error) {
		return rdit.Page(page).Do(ctx)
	})
}

// All fetches all matching [MarketInsiderTradeItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestDealsInsiderTrades.Page] and [RequestDealsInsiderTrades.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For large result sets, early termination or page-level checkpointing, use
// [RequestDealsInsiderTrades.Iter] or [RequestDealsInsiderTrades.Page] with
// [RequestDealsInsiderTrades.Do].
func (rdit RequestDealsInsiderTrades) All(ctx context.Context) ([]MarketInsiderTradeItem, error) {
	return collectAll(rdit.Page(defaultPage).PageSize(maxDealsInsiderTradesPageSize).Iter(ctx))
}
