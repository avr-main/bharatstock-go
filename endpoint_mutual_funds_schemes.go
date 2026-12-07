package bharatstock

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/mf/schemes query parameters.
const (
	defaultMFSchemesLimit = 50
	minMFSchemesLimit     = 1
	maxMFSchemesLimit     = 500
)

// RequestMFSchemes builds a request for GET /v1/mf/schemes.
// A zero-value RequestMFSchemes is not usable.
// Construct a RequestMFSchemes with [MutualFundsService.Schemes] and send it with
// [RequestMFSchemes.Do], [RequestMFSchemes.Iter] or [RequestMFSchemes.All].
// RequestMFSchemes is safe for concurrent use by multiple goroutines.
type RequestMFSchemes struct {
	client      *Client
	query       string
	querySet    bool
	amc         string
	amcSet      bool
	category    string
	categorySet bool
	plan        string
	planSet     bool
	option      string
	optionSet   bool
	isin        string
	isinSet     bool
	limit       int
	limitSet    bool
	offset      int
}

// Schemes builds an offset-paginated [RequestMFSchemes] to list or search AMFI mutual fund schemes
// across all AMCs, sorted by scheme name.
// Call [RequestMFSchemes.Do], [RequestMFSchemes.Iter] or [RequestMFSchemes.All] to fetch results.
func (mfs *MutualFundsService) Schemes() RequestMFSchemes {
	return RequestMFSchemes{
		client: mfs.getClient(),
		limit:  defaultMFSchemesLimit,
		offset: defaultOffset,
	}
}

// Query filters schemes by case-insensitive substring match on scheme name.
// If q is empty or whitespace-only, [RequestMFSchemes.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfs RequestMFSchemes) Query(q string) RequestMFSchemes {
	rmfs.query = q
	rmfs.querySet = true
	return rmfs
}

// AMC filters schemes by case-insensitive substring match on AMC name.
// If amc is empty or whitespace-only, [RequestMFSchemes.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfs RequestMFSchemes) AMC(amc string) RequestMFSchemes {
	rmfs.amc = amc
	rmfs.amcSet = true
	return rmfs
}

// Category filters schemes by case-insensitive substring match on AMFI category (for example, "Flexi Cap").
// If category is empty or whitespace-only, [RequestMFSchemes.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfs RequestMFSchemes) Category(category string) RequestMFSchemes {
	rmfs.category = category
	rmfs.categorySet = true
	return rmfs
}

// Plan filters schemes by case-insensitive substring match on plan (for example, "Direct" or "Regular").
// If plan is empty or whitespace-only, [RequestMFSchemes.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfs RequestMFSchemes) Plan(plan string) RequestMFSchemes {
	rmfs.plan = plan
	rmfs.planSet = true
	return rmfs
}

// Option filters schemes by case-insensitive substring match on option (for example, "Growth" or "IDCW").
// If option is empty or whitespace-only, [RequestMFSchemes.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfs RequestMFSchemes) Option(option string) RequestMFSchemes {
	rmfs.option = option
	rmfs.optionSet = true
	return rmfs
}

// ISIN filters schemes by exact match on growth or dividend-reinvestment ISIN.
// If isin is empty or whitespace-only, [RequestMFSchemes.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfs RequestMFSchemes) ISIN(isin string) RequestMFSchemes {
	rmfs.isin = isin
	rmfs.isinSet = true
	return rmfs
}

// Limit sets the maximum number of schemes per offset window, from 1 through 500.
// When unset, the default is 50 for [RequestMFSchemes.Do] and 500 for [RequestMFSchemes.Iter].
func (rmfs RequestMFSchemes) Limit(limit int) RequestMFSchemes {
	rmfs.limit = limit
	rmfs.limitSet = true
	return rmfs
}

// Offset sets the 0-based number of schemes to skip.
// The default is 0.
func (rmfs RequestMFSchemes) Offset(offset int) RequestMFSchemes {
	rmfs.offset = offset
	return rmfs
}

// queryBuilder validates scheme list parameters and encodes them as URL query values.
func (rmfs RequestMFSchemes) queryBuilder() (url.Values, error) {
	if err := validateLimit(rmfs.limit, minMFSchemesLimit, maxMFSchemesLimit, "RequestMFSchemes", "limit"); err != nil {
		return nil, err
	}
	if err := validateOffset(rmfs.offset, "RequestMFSchemes"); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("limit", strconv.Itoa(rmfs.limit))
	params.Set("offset", strconv.Itoa(rmfs.offset))
	if rmfs.querySet {
		q, err := validateQuery(rmfs.query, "RequestMFSchemes", "query")
		if err != nil {
			return nil, err
		}
		params.Set("q", q)
	}
	if rmfs.amcSet {
		amc, err := validateQuery(rmfs.amc, "RequestMFSchemes", "amc")
		if err != nil {
			return nil, err
		}
		params.Set("amc", amc)
	}
	if rmfs.categorySet {
		category, err := validateQuery(rmfs.category, "RequestMFSchemes", "category")
		if err != nil {
			return nil, err
		}
		params.Set("category", category)
	}
	if rmfs.planSet {
		plan, err := validateQuery(rmfs.plan, "RequestMFSchemes", "plan")
		if err != nil {
			return nil, err
		}
		params.Set("plan", plan)
	}
	if rmfs.optionSet {
		option, err := validateQuery(rmfs.option, "RequestMFSchemes", "option")
		if err != nil {
			return nil, err
		}
		params.Set("option", option)
	}
	if rmfs.isinSet {
		isin, err := validateQuery(rmfs.isin, "RequestMFSchemes", "isin")
		if err != nil {
			return nil, err
		}
		params.Set("isin", isin)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/mf/schemes for one offset window of results.
// If ctx is nil, rmfs was not constructed with [MutualFundsService.Schemes] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfs RequestMFSchemes) Do(ctx context.Context) (*OffsetPage[MFScheme], error) {
	if rmfs.client == nil {
		return nil, fmt.Errorf("%w: RequestMFSchemes must be created with Client.MutualFunds.Schemes", ErrInvalidArgument)
	}
	params, err := rmfs.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result OffsetPage[MFScheme]
	if err := rmfs.client.makeRequest(ctx, "/v1/mf/schemes", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Iter returns an iterator that lazily fetches matching [MFScheme] rows across offset windows
// starting from the configured offset.
// Iteration stops when no more records remain, on an error or when the caller stops ranging.
// When [RequestMFSchemes.Limit] is unset, Iter defaults to 500 results per window.
// Validation, API and response-size errors match [RequestMFSchemes.Do].
func (rmfs RequestMFSchemes) Iter(ctx context.Context) iter.Seq2[MFScheme, error] {
	// Upgrade unset limit to the endpoint maximum to decrease API requests.
	if !rmfs.limitSet {
		rmfs = rmfs.Limit(maxMFSchemesLimit)
	}
	return iterOffsets(ctx, rmfs.offset, func(ctx context.Context, offset int) (*OffsetPage[MFScheme], error) {
		return rmfs.Offset(offset).Do(ctx)
	})
}

// All fetches all matching [MFScheme] rows sequentially from offset 0 at 500 results per window.
// All overrides chained [RequestMFSchemes.Offset] and [RequestMFSchemes.Limit] values.
//
// Note: Each fetched window counts as one API request against the daily quota.
//
// If a window request fails, All discards partial results and returns nil and the error.
// For large result sets, early termination or offset-level checkpointing, use
// [RequestMFSchemes.Iter] or [RequestMFSchemes.Offset] with [RequestMFSchemes.Do].
func (rmfs RequestMFSchemes) All(ctx context.Context) ([]MFScheme, error) {
	return collectAll(rmfs.Offset(defaultOffset).Limit(maxMFSchemesLimit).Iter(ctx))
}
