package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/stocks/{ticker}/corporate-actions query parameters.
const (
	defaultStocksCorporateActionsPageSize = 50
	minStocksCorporateActionsPageSize     = 1
	maxStocksCorporateActionsPageSize     = 200
)

// RequestStocksCorporateActions builds a request for GET /v1/stocks/{ticker}/corporate-actions.
// A zero-value RequestStocksCorporateActions is not usable.
// Construct a RequestStocksCorporateActions with [StocksService.CorporateActions] and send it with
// [RequestStocksCorporateActions.Do], [RequestStocksCorporateActions.Iter] or [RequestStocksCorporateActions.All].
// RequestStocksCorporateActions is safe for concurrent use by multiple goroutines.
type RequestStocksCorporateActions struct {
	client        *Client
	ticker        string
	actionType    string
	actionTypeSet bool
	page          int
	pageSize      int
	pageSizeSet   bool
	exchange      string
	exchangeSet   bool
}

// CorporateActions builds a [RequestStocksCorporateActions] for corporate actions of a stock, ordered
// most recent ex-date first.
// ticker accepts an exchange symbol (for example, "RELIANCE") or an ISIN.
// Call [RequestStocksCorporateActions.Do], [RequestStocksCorporateActions.Iter] or
// [RequestStocksCorporateActions.All] to fetch results.
func (ss *StocksService) CorporateActions(ticker string) RequestStocksCorporateActions {
	return RequestStocksCorporateActions{
		client:   ss.getClient(),
		ticker:   ticker,
		page:     defaultPage,
		pageSize: defaultStocksCorporateActionsPageSize,
	}
}

// ActionType filters corporate actions by normalized category (case-insensitive).
// Permitted values are "dividend", "bonus", "preference_bonus", "split", "rights", "buyback", "merger",
// "demerger", "scheme_of_arrangement", "capital_reduction", "consolidation", "delisting", "meeting",
// "resolution_plan", "interest_payment", "share_reissue" and "other".
// When omitted, results include all action types.
func (rsca RequestStocksCorporateActions) ActionType(actionType string) RequestStocksCorporateActions {
	rsca.actionType = actionType
	rsca.actionTypeSet = true
	return rsca
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rsca RequestStocksCorporateActions) Page(page int) RequestStocksCorporateActions {
	rsca.page = page
	return rsca
}

// PageSize sets the number of corporate actions per page, from 1 through 200.
// When unset, the default is 50 for [RequestStocksCorporateActions.Do] and 200 for
// [RequestStocksCorporateActions.Iter].
func (rsca RequestStocksCorporateActions) PageSize(pageSize int) RequestStocksCorporateActions {
	rsca.pageSize = pageSize
	rsca.pageSizeSet = true
	return rsca
}

// Exchange disambiguates a ticker shared across exchanges ("NSE" or "BSE", case-insensitive).
// When omitted, the API resolves the default listing.
func (rsca RequestStocksCorporateActions) Exchange(exchange string) RequestStocksCorporateActions {
	rsca.exchange = exchange
	rsca.exchangeSet = true
	return rsca
}

// queryBuilder validates corporate-action parameters and encodes them as URL query values.
func (rsca RequestStocksCorporateActions) queryBuilder() (url.Values, error) {
	if err := validatePage(rsca.page, "RequestStocksCorporateActions"); err != nil {
		return nil, err
	}
	if err := validateLimit(rsca.pageSize, minStocksCorporateActionsPageSize, maxStocksCorporateActionsPageSize, "RequestStocksCorporateActions", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rsca.page))
	params.Set("page_size", strconv.Itoa(rsca.pageSize))
	if rsca.actionTypeSet {
		actionType, err := validateAllowed(rsca.actionType, allowedActionTypes, "RequestStocksCorporateActions", "action_type")
		if err != nil {
			return nil, err
		}
		params.Set("action_type", actionType)
	}
	if rsca.exchangeSet {
		exchange, err := validateAllowed(rsca.exchange, allowedExchanges, "RequestStocksCorporateActions", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/stocks/{ticker}/corporate-actions for one page of results.
// If ctx is nil, rsca was not constructed with [StocksService.CorporateActions] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rsca RequestStocksCorporateActions) Do(ctx context.Context) (*Page[CorporateActionItem], error) {
	if rsca.client == nil {
		return nil, fmt.Errorf("%w: RequestStocksCorporateActions must be created with Client.Stocks.CorporateActions", ErrInvalidArgument)
	}
	ticker, err := validatePathSegment(rsca.ticker, "RequestStocksCorporateActions", "ticker")
	if err != nil {
		return nil, err
	}
	params, err := rsca.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[CorporateActionItem]
	if err := rsca.client.makeRequest(ctx, "/v1/stocks/"+ticker+"/corporate-actions", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [CorporateActionItem] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestStocksCorporateActions.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestStocksCorporateActions.Do].
func (rsca RequestStocksCorporateActions) Iter(ctx context.Context) iter.Seq2[CorporateActionItem, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rsca.pageSizeSet {
		rsca = rsca.PageSize(maxStocksCorporateActionsPageSize)
	}
	return iterPages(ctx, rsca.page, func(ctx context.Context, page int) (*Page[CorporateActionItem], error) {
		return rsca.Page(page).Do(ctx)
	})
}

// All fetches all matching [CorporateActionItem] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestStocksCorporateActions.Page] and
// [RequestStocksCorporateActions.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestStocksCorporateActions.Iter]
// or [RequestStocksCorporateActions.Page] with [RequestStocksCorporateActions.Do].
func (rsca RequestStocksCorporateActions) All(ctx context.Context) ([]CorporateActionItem, error) {
	return collectAll(rsca.Page(defaultPage).PageSize(maxStocksCorporateActionsPageSize).Iter(ctx))
}
