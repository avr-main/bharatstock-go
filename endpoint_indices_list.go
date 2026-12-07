package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/indices query parameters.
const (
	defaultIndicesListPageSize   = 50
	minIndicesListPageSize       = 1
	maxIndicesListPageSize       = 200
	defaultIndicesListActiveOnly = true
)

// RequestIndicesList builds a request for GET /v1/indices.
// A zero-value RequestIndicesList is not usable.
// Construct a RequestIndicesList with [IndicesService.List] and send it with
// [RequestIndicesList.Do], [RequestIndicesList.Iter] or [RequestIndicesList.All].
// RequestIndicesList is safe for concurrent use by multiple goroutines.
type RequestIndicesList struct {
	client      *Client
	category    string
	categorySet bool
	activeOnly  bool
	page        int
	pageSize    int
	pageSizeSet bool
}

// List builds a [RequestIndicesList] for tracked NSE indices, optionally filtered by category or
// active status.
// Call [RequestIndicesList.Do], [RequestIndicesList.Iter] or [RequestIndicesList.All] to fetch results.
func (is *IndicesService) List() RequestIndicesList {
	return RequestIndicesList{
		client:     is.getClient(),
		activeOnly: defaultIndicesListActiveOnly,
		page:       defaultPage,
		pageSize:   defaultIndicesListPageSize,
	}
}

// Category filters indices by exact category name (for example, "BROAD MARKET INDICES" or
// "SECTORAL INDICES").
// If category is empty or whitespace-only, [RequestIndicesList.Do] returns an error that wraps
// [ErrInvalidArgument].
func (ril RequestIndicesList) Category(category string) RequestIndicesList {
	ril.category = category
	ril.categorySet = true
	return ril
}

// ActiveOnly excludes inactive indices when true.
// The default is true.
// Pass false to include active and inactive indices.
func (ril RequestIndicesList) ActiveOnly(activeOnly bool) RequestIndicesList {
	ril.activeOnly = activeOnly
	return ril
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (ril RequestIndicesList) Page(page int) RequestIndicesList {
	ril.page = page
	return ril
}

// PageSize sets the number of indices per page, from 1 through 200.
// When unset, the default is 50 for [RequestIndicesList.Do] and 200 for [RequestIndicesList.Iter].
func (ril RequestIndicesList) PageSize(pageSize int) RequestIndicesList {
	ril.pageSize = pageSize
	ril.pageSizeSet = true
	return ril
}

// queryBuilder validates index list parameters and encodes them as URL query values.
func (ril RequestIndicesList) queryBuilder() (url.Values, error) {
	if err := validatePage(ril.page, "RequestIndicesList"); err != nil {
		return nil, err
	}
	if err := validateLimit(ril.pageSize, minIndicesListPageSize, maxIndicesListPageSize, "RequestIndicesList", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("active_only", strconv.FormatBool(ril.activeOnly))
	params.Set("page", strconv.Itoa(ril.page))
	params.Set("page_size", strconv.Itoa(ril.pageSize))
	if ril.categorySet {
		// Preserve category case for exact server-side matching.
		category, err := validateQuery(ril.category, "RequestIndicesList", "category")
		if err != nil {
			return nil, err
		}
		params.Set("category", category)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/indices for one page of results.
// If ctx is nil, ril was not constructed with [IndicesService.List] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (ril RequestIndicesList) Do(ctx context.Context) (*Page[IndexSummary], error) {
	if ril.client == nil {
		return nil, fmt.Errorf("%w: RequestIndicesList must be created with Client.Indices.List", ErrInvalidArgument)
	}
	params, err := ril.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[IndexSummary]
	if err := ril.client.makeRequest(ctx, "/v1/indices", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [IndexSummary] rows across pages starting
// from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestIndicesList.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestIndicesList.Do].
func (ril RequestIndicesList) Iter(ctx context.Context) iter.Seq2[IndexSummary, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !ril.pageSizeSet {
		ril = ril.PageSize(maxIndicesListPageSize)
	}
	return iterPages(ctx, ril.page, func(ctx context.Context, page int) (*Page[IndexSummary], error) {
		return ril.Page(page).Do(ctx)
	})
}

// All fetches all matching [IndexSummary] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestIndicesList.Page] and [RequestIndicesList.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For early termination or page-level checkpointing, use [RequestIndicesList.Iter]
// or [RequestIndicesList.Page] with [RequestIndicesList.Do].
func (ril RequestIndicesList) All(ctx context.Context) ([]IndexSummary, error) {
	return collectAll(ril.Page(defaultPage).PageSize(maxIndicesListPageSize).Iter(ctx))
}
