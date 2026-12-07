package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"slices"
	"strconv"
)

// Default and bound values for GET /v1/screener query parameters.
const (
	defaultScreenerPageSize  = 50
	minScreenerPageSize      = 1
	maxScreenerPageSize      = 200
	defaultScreenerSortBy    = "market_cap"
	defaultScreenerSortOrder = "desc"
)

// screenerFilter holds one structured or raw filter expression in [RequestScreener].
type screenerFilter struct {
	metric string
	op     string
	value  float64
	raw    string
	isRaw  bool
}

// RequestScreener builds a request for GET /v1/screener.
// A zero-value RequestScreener is not usable.
// Construct a RequestScreener with [Client.Screener] and send it with [RequestScreener.Do],
// [RequestScreener.Iter] or [RequestScreener.All].
// RequestScreener is safe for concurrent use by multiple goroutines.
type RequestScreener struct {
	client      *Client
	page        int
	pageSize    int
	pageSizeSet bool
	filters     []screenerFilter
	sector      string
	sectorSet   bool
	exchange    string
	exchangeSet bool
	sortBy      string
	sortByRaw   bool
	sortOrder   string
}

// Screener builds a [RequestScreener] to filter and sort stocks across 72 pre-computed daily metrics.
// Call [RequestScreener.Do], [RequestScreener.Iter] or [RequestScreener.All] to fetch results.
func (c *Client) Screener() RequestScreener {
	return RequestScreener{
		client:    c,
		page:      defaultPage,
		pageSize:  defaultScreenerPageSize,
		sortBy:    defaultScreenerSortBy,
		sortOrder: defaultScreenerSortOrder,
	}
}

// Page sets the 1-based page number to fetch.
// The default is 1.
func (rs RequestScreener) Page(page int) RequestScreener {
	rs.page = page
	return rs
}

// PageSize sets the number of results per page, from 1 through 200.
// When unset, the default is 50 for [RequestScreener.Do] and 200 for [RequestScreener.Iter].
func (rs RequestScreener) PageSize(pageSize int) RequestScreener {
	rs.pageSize = pageSize
	rs.pageSizeSet = true
	return rs
}

// Filter appends one metric filter combined with AND logic.
// op must be "gt", "lt", "gte", "lte" or "eq" (case-insensitive), and value must be finite.
// Stocks with null for a filtered metric are excluded from matching results.
func (rs RequestScreener) Filter(metric, op string, value float64) RequestScreener {
	rs.filters = append(slices.Clone(rs.filters), screenerFilter{
		metric: metric,
		op:     op,
		value:  value,
	})
	return rs
}

// FilterGT appends a greater-than filter (metric > value).
func (rs RequestScreener) FilterGT(metric string, value float64) RequestScreener {
	return rs.Filter(metric, "gt", value)
}

// FilterLT appends a less-than filter (metric < value).
func (rs RequestScreener) FilterLT(metric string, value float64) RequestScreener {
	return rs.Filter(metric, "lt", value)
}

// FilterGTE appends a greater-than-or-equal filter (metric >= value).
func (rs RequestScreener) FilterGTE(metric string, value float64) RequestScreener {
	return rs.Filter(metric, "gte", value)
}

// FilterLTE appends a less-than-or-equal filter (metric <= value).
func (rs RequestScreener) FilterLTE(metric string, value float64) RequestScreener {
	return rs.Filter(metric, "lte", value)
}

// FilterEQ appends an equality filter (metric == value).
func (rs RequestScreener) FilterEQ(metric string, value float64) RequestScreener {
	return rs.Filter(metric, "eq", value)
}

// FilterRaw appends a raw "metric.operator.value" filter expression without metric or operator allowlist checks.
// Use FilterRaw only for newly added upstream metrics or operators.
func (rs RequestScreener) FilterRaw(expr string) RequestScreener {
	rs.filters = append(slices.Clone(rs.filters), screenerFilter{
		raw:   expr,
		isRaw: true,
	})
	return rs
}

// Sector filters results by exact sector name.
func (rs RequestScreener) Sector(sector string) RequestScreener {
	rs.sector = sector
	rs.sectorSet = true
	return rs
}

// Exchange filters results to one exchange ("NSE" or "BSE", case-insensitive).
// When omitted, results include stocks from NSE and BSE.
func (rs RequestScreener) Exchange(exchange string) RequestScreener {
	rs.exchange = exchange
	rs.exchangeSet = true
	return rs
}

// SortBy sets the metric used to sort results.
// The default is "market_cap".
// Use [RequestScreener.SortByRaw] for newly added upstream metrics.
func (rs RequestScreener) SortBy(metric string) RequestScreener {
	rs.sortBy = metric
	rs.sortByRaw = false
	return rs
}

// SortByRaw sets the sort_by metric verbatim without allowlist validation.
// Use SortByRaw only for newly added upstream sort metrics.
func (rs RequestScreener) SortByRaw(metric string) RequestScreener {
	rs.sortBy = metric
	rs.sortByRaw = true
	return rs
}

// SortOrder sets the sort direction to "desc" or "asc" (case-insensitive).
// The default is "desc".
func (rs RequestScreener) SortOrder(order string) RequestScreener {
	rs.sortOrder = order
	return rs
}

// queryBuilder validates screener parameters and encodes them as URL query values.
func (rs RequestScreener) queryBuilder() (url.Values, error) {
	if err := validatePage(rs.page, "RequestScreener"); err != nil {
		return nil, err
	}
	if err := validateLimit(rs.pageSize, minScreenerPageSize, maxScreenerPageSize, "RequestScreener", "page_size"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("page", strconv.Itoa(rs.page))
	params.Set("page_size", strconv.Itoa(rs.pageSize))
	if rs.sortByRaw {
		sortBy, err := validateQuery(rs.sortBy, "RequestScreener", "sort_by")
		if err != nil {
			return nil, err
		}
		params.Set("sort_by", sortBy)
	} else {
		sortBy, err := validateScreenerSortBy(rs.sortBy, "RequestScreener")
		if err != nil {
			return nil, err
		}
		params.Set("sort_by", sortBy)
	}
	sortOrder, err := validateAllowed(rs.sortOrder, allowedSortOrders, "RequestScreener", "sort_order")
	if err != nil {
		return nil, err
	}
	params.Set("sort_order", sortOrder)
	if rs.sectorSet {
		// Preserve sector case for exact server-side matching.
		sector, err := validateQuery(rs.sector, "RequestScreener", "sector")
		if err != nil {
			return nil, err
		}
		params.Set("sector", sector)
	}
	if rs.exchangeSet {
		exchange, err := validateAllowed(rs.exchange, allowedExchanges, "RequestScreener", "exchange")
		if err != nil {
			return nil, err
		}
		params.Set("exchange", exchange)
	}
	for _, f := range rs.filters {
		if f.isRaw {
			expr, err := validateQuery(f.raw, "RequestScreener", "filter")
			if err != nil {
				return nil, err
			}
			params.Add("filter", expr)
			continue
		}
		metric, err := validateScreenerMetric(f.metric, "RequestScreener")
		if err != nil {
			return nil, err
		}
		op, err := validateAllowed(f.op, allowedFilterOps, "RequestScreener", "filter operator")
		if err != nil {
			return nil, err
		}
		if err := validateFiniteFloat(f.value, "RequestScreener", "filter value"); err != nil {
			return nil, err
		}
		// Normalize -0.0 to 0 so formatted expressions never emit "-0".
		val := f.value
		if val == 0 {
			val = 0
		}
		params.Add("filter", metric+"."+op+"."+strconv.FormatFloat(val, 'f', -1, 64))
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/screener for one page of results.
// If ctx is nil, rs was not constructed with [Client.Screener] or validation fails, Do returns an error
// that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rs RequestScreener) Do(ctx context.Context) (*Page[ScreenerResult], error) {
	if rs.client == nil {
		return nil, fmt.Errorf("%w: RequestScreener must be created with Client.Screener", ErrInvalidArgument)
	}
	params, err := rs.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result Page[ScreenerResult]
	if err := rs.client.makeRequest(ctx, "/v1/screener", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [ScreenerResult] rows across pages starting from
// the configured page.
// Iteration stops after the last page, on an error or when the caller stops ranging.
// When [RequestScreener.PageSize] is unset, Iter defaults to 200 results per page.
// Validation, API and response-size errors match [RequestScreener.Do].
func (rs RequestScreener) Iter(ctx context.Context) iter.Seq2[ScreenerResult, error] {
	// Upgrade unset page size to the endpoint maximum to decrease API requests.
	if !rs.pageSizeSet {
		rs = rs.PageSize(maxScreenerPageSize)
	}
	return iterPages(ctx, rs.page, func(ctx context.Context, page int) (*Page[ScreenerResult], error) {
		return rs.Page(page).Do(ctx)
	})
}

// All fetches all matching [ScreenerResult] rows sequentially from page 1 at 200 results per page.
// All overrides chained [RequestScreener.Page] and [RequestScreener.PageSize] values.
//
// Note: Each fetched page counts as one API request against the daily quota.
//
// If a page request fails, All discards partial results and returns nil and the error.
// For large result sets, early termination or page-level checkpointing, use [RequestScreener.Iter]
// or [RequestScreener.Page] with [RequestScreener.Do].
func (rs RequestScreener) All(ctx context.Context) ([]ScreenerResult, error) {
	return collectAll(rs.Page(defaultPage).PageSize(maxScreenerPageSize).Iter(ctx))
}
