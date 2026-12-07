package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/mf/portfolios/{scheme_name}/holdings query parameters.
const (
	defaultMFPortfolioHoldingsPageSize = 50
	minMFPortfolioHoldingsPageSize     = 1
	maxMFPortfolioHoldingsPageSize     = 100
)

// RequestMFPortfolioHoldings builds a request for GET /v1/mf/portfolios/{scheme_name}/holdings.
// A zero-value RequestMFPortfolioHoldings is not usable.
// Construct a RequestMFPortfolioHoldings with [MutualFundsService.PortfolioHoldings] and send it
// with [RequestMFPortfolioHoldings.Do], [RequestMFPortfolioHoldings.Iter] or
// [RequestMFPortfolioHoldings.All].
// RequestMFPortfolioHoldings is safe for concurrent use by multiple goroutines.
type RequestMFPortfolioHoldings struct {
	client      *Client
	schemeName  string
	month       string
	monthSet    bool
	page        int
	pageSize    int
	pageSizeSet bool
}

// PortfolioHoldings builds a [RequestMFPortfolioHoldings] for monthly portfolio holdings of a
// mutual fund scheme.
// Results cover all instrument classes and include month-over-month quantity change and disclosure
// metadata.
// schemeName must match a stored holdings scheme name from [MutualFundsService.Portfolios], not an
// AMFI scheme_code.
// Call [RequestMFPortfolioHoldings.Do], [RequestMFPortfolioHoldings.Iter] or
// [RequestMFPortfolioHoldings.All] to fetch results.
func (mfs *MutualFundsService) PortfolioHoldings(schemeName string) RequestMFPortfolioHoldings {
	return RequestMFPortfolioHoldings{
		client:     mfs.getClient(),
		schemeName: schemeName,
		page:       defaultPage,
		pageSize:   defaultMFPortfolioHoldingsPageSize,
	}
}

// Month filters holdings to one portfolio disclosure month in YYYY-MM format (for example, "2026-08").
// When omitted, results use the latest available month.
// If month is empty or malformed, [RequestMFPortfolioHoldings.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfph RequestMFPortfolioHoldings) Month(month string) RequestMFPortfolioHoldings {
	rmfph.month = month
	rmfph.monthSet = true
	return rmfph
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rmfph RequestMFPortfolioHoldings) Page(page int) RequestMFPortfolioHoldings {
	rmfph.page = page
	return rmfph
}

// PageSize sets the number of holdings per page, from 1 through 100.
// When unset, the default is 50 for [RequestMFPortfolioHoldings.Do] and 100 for
// [RequestMFPortfolioHoldings.Iter].
func (rmfph RequestMFPortfolioHoldings) PageSize(pageSize int) RequestMFPortfolioHoldings {
	rmfph.pageSize = pageSize
	rmfph.pageSizeSet = true
	return rmfph
}

// queryBuilder validates portfolio holdings parameters and encodes them as URL query values.
func (rmfph RequestMFPortfolioHoldings) queryBuilder() (url.Values, error) {
	if err := validatePage(rmfph.page, "RequestMFPortfolioHoldings"); err != nil {
		return nil, err
	}
	if err := validateLimit(rmfph.pageSize, minMFPortfolioHoldingsPageSize, maxMFPortfolioHoldingsPageSize, "RequestMFPortfolioHoldings", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rmfph.page))
	params.Set("page_size", strconv.Itoa(rmfph.pageSize))
	if rmfph.monthSet {
		month, err := validateMonth(rmfph.month, "RequestMFPortfolioHoldings", "month")
		if err != nil {
			return nil, err
		}
		params.Set("month", month)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/mf/portfolios/{scheme_name}/holdings for one page of
// results, including portfolio disclosure metadata and holdings.
// For an unknown schemeName, the API responds with HTTP 200, empty Data and nil PortfolioDate and
// CoveragePct instead of HTTP 404.
// If ctx is nil, rmfph was not constructed with [MutualFundsService.PortfolioHoldings] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfph RequestMFPortfolioHoldings) Do(ctx context.Context) (*MFPortfolioHoldingsPage, error) {
	if rmfph.client == nil {
		return nil, fmt.Errorf("%w: RequestMFPortfolioHoldings must be created with Client.MutualFunds.PortfolioHoldings", ErrInvalidArgument)
	}
	schemeName, err := validatePathSegment(rmfph.schemeName, "RequestMFPortfolioHoldings", "scheme_name")
	if err != nil {
		return nil, err
	}
	params, err := rmfph.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result MFPortfolioHoldingsPage
	if err := rmfph.client.makeRequest(ctx, "/v1/mf/portfolios/"+schemeName+"/holdings", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [MFPortfolioHolding] rows across pages
// starting from the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestMFPortfolioHoldings.PageSize] is unset, Iter defaults to 100 results per page.
// Validation, API and response-size errors match [RequestMFPortfolioHoldings.Do].
//
// Iter yields only individual [MFPortfolioHolding] rows.
// Use [RequestMFPortfolioHoldings.Do] to read portfolio metadata (for example, PortfolioDate,
// CoveragePct or RestatedOn).
func (rmfph RequestMFPortfolioHoldings) Iter(ctx context.Context) iter.Seq2[MFPortfolioHolding, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rmfph.pageSizeSet {
		rmfph = rmfph.PageSize(maxMFPortfolioHoldingsPageSize)
	}
	return iterPages(ctx, rmfph.page, func(ctx context.Context, page int) (*Page[MFPortfolioHolding], error) {
		res, err := rmfph.Page(page).Do(ctx)
		if err != nil {
			return nil, err
		}
		return &Page[MFPortfolioHolding]{
			Data:       res.Data,
			Pagination: res.Pagination,
		}, nil
	})
}

// All fetches all matching [MFPortfolioHolding] rows sequentially from page 1 at 100 results per page.
// All overrides chained [RequestMFPortfolioHoldings.Page] and
// [RequestMFPortfolioHoldings.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// All returns only individual [MFPortfolioHolding] rows.
// Use [RequestMFPortfolioHoldings.Do] for portfolio metadata (for example, PortfolioDate,
// CoveragePct or RestatedOn) or [RequestMFPortfolioHoldings.Iter] for early termination.
func (rmfph RequestMFPortfolioHoldings) All(ctx context.Context) ([]MFPortfolioHolding, error) {
	return collectAll(rmfph.Page(defaultPage).PageSize(maxMFPortfolioHoldingsPageSize).Iter(ctx))
}
