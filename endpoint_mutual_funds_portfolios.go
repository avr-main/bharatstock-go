package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/mf/portfolios query parameters.
const (
	defaultMFPortfoliosLimit = 50
	minMFPortfoliosLimit     = 1
	maxMFPortfoliosLimit     = 200
)

// RequestMFPortfolios builds a request for GET /v1/mf/portfolios.
// A zero-value RequestMFPortfolios is not usable.
// Construct a RequestMFPortfolios with [MutualFundsService.Portfolios] and send it with
// [RequestMFPortfolios.Do], [RequestMFPortfolios.Iter] or [RequestMFPortfolios.All].
// RequestMFPortfolios is safe for concurrent use by multiple goroutines.
type RequestMFPortfolios struct {
	client       *Client
	query        string
	querySet     bool
	fundHouse    string
	fundHouseSet bool
	limit        int
	limitSet     bool
	offset       int
}

// Portfolios builds an offset-paginated [RequestMFPortfolios] to list mutual fund schemes with
// monthly portfolio holdings, sorted by scheme name.
// Pass returned SchemeName values to [MutualFundsService.PortfolioHoldings].
// Call [RequestMFPortfolios.Do], [RequestMFPortfolios.Iter] or [RequestMFPortfolios.All] to
// fetch results.
func (mfs *MutualFundsService) Portfolios() RequestMFPortfolios {
	return RequestMFPortfolios{
		client: mfs.getClient(),
		limit:  defaultMFPortfoliosLimit,
		offset: defaultOffset,
	}
}

// Query filters portfolios by case-insensitive substring match on scheme name.
// If q is empty or whitespace-only, [RequestMFPortfolios.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfp RequestMFPortfolios) Query(q string) RequestMFPortfolios {
	rmfp.query = q
	rmfp.querySet = true
	return rmfp
}

// FundHouse filters portfolios by case-insensitive substring match on fund house or AMC name (for example, "HDFC").
// If fundHouse is empty or whitespace-only, [RequestMFPortfolios.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfp RequestMFPortfolios) FundHouse(fundHouse string) RequestMFPortfolios {
	rmfp.fundHouse = fundHouse
	rmfp.fundHouseSet = true
	return rmfp
}

// Limit sets the maximum number of portfolios per offset window, from 1 through 200.
// When unset, the default is 50 for [RequestMFPortfolios.Do] and 200 for [RequestMFPortfolios.Iter].
func (rmfp RequestMFPortfolios) Limit(limit int) RequestMFPortfolios {
	rmfp.limit = limit
	rmfp.limitSet = true
	return rmfp
}

// Offset sets the 0-based number of portfolios to skip.
// The default is 0.
func (rmfp RequestMFPortfolios) Offset(offset int) RequestMFPortfolios {
	rmfp.offset = offset
	return rmfp
}

// queryBuilder validates portfolio list parameters and encodes them as URL query values.
func (rmfp RequestMFPortfolios) queryBuilder() (url.Values, error) {
	if err := validateLimit(rmfp.limit, minMFPortfoliosLimit, maxMFPortfoliosLimit, "RequestMFPortfolios", "limit"); err != nil {
		return nil, err
	}
	if err := validateOffset(rmfp.offset, "RequestMFPortfolios"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("limit", strconv.Itoa(rmfp.limit))
	params.Set("offset", strconv.Itoa(rmfp.offset))
	if rmfp.querySet {
		q, err := validateQuery(rmfp.query, "RequestMFPortfolios", "query")
		if err != nil {
			return nil, err
		}
		params.Set("q", q)
	}
	if rmfp.fundHouseSet {
		fundHouse, err := validateQuery(rmfp.fundHouse, "RequestMFPortfolios", "fund_house")
		if err != nil {
			return nil, err
		}
		params.Set("fund_house", fundHouse)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/mf/portfolios for one offset window of results.
// If ctx is nil, rmfp was not constructed with [MutualFundsService.Portfolios] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfp RequestMFPortfolios) Do(ctx context.Context) (*OffsetPage[MFPortfolioSummary], error) {
	if rmfp.client == nil {
		return nil, fmt.Errorf("%w: RequestMFPortfolios must be created with Client.MutualFunds.Portfolios", ErrInvalidArgument)
	}
	params, err := rmfp.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result OffsetPage[MFPortfolioSummary]
	if err := rmfp.client.makeRequest(ctx, "/v1/mf/portfolios", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [MFPortfolioSummary] rows across offset
// windows starting from the configured offset.
// Iteration stops when no more records remain, on an error or when the caller stops ranging.
// When [RequestMFPortfolios.Limit] is unset, Iter defaults to 200 results per window.
// Validation, API and response-size errors match [RequestMFPortfolios.Do].
func (rmfp RequestMFPortfolios) Iter(ctx context.Context) iter.Seq2[MFPortfolioSummary, error] {
	// Upgrade unset limit to the endpoint maximum to decrease API requests.
	if !rmfp.limitSet {
		rmfp = rmfp.Limit(maxMFPortfoliosLimit)
	}
	return iterOffsets(ctx, rmfp.offset, func(ctx context.Context, offset int) (*OffsetPage[MFPortfolioSummary], error) {
		return rmfp.Offset(offset).Do(ctx)
	})
}

// All fetches all matching [MFPortfolioSummary] rows sequentially from offset 0 at 200 results per window.
// All overrides chained [RequestMFPortfolios.Offset] and [RequestMFPortfolios.Limit] values.
//
// Note: Each fetched window counts as one API request against the daily quota.
//
// If a window request fails, All discards partial results and returns nil and the error.
// For early termination or offset-level checkpointing, use [RequestMFPortfolios.Iter]
// or [RequestMFPortfolios.Offset] with [RequestMFPortfolios.Do].
func (rmfp RequestMFPortfolios) All(ctx context.Context) ([]MFPortfolioSummary, error) {
	return collectAll(rmfp.Offset(defaultOffset).Limit(maxMFPortfoliosLimit).Iter(ctx))
}
