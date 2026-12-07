package bharatstock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Default and bound values for GET /v1/mf/schemes/{scheme_code}/nav query parameters.
const (
	defaultMFSchemeNAVLimit = 400
	minMFSchemeNAVLimit     = 1
	maxMFSchemeNAVLimit     = 5000
)

// RequestMFSchemeNAV builds a request for GET /v1/mf/schemes/{scheme_code}/nav.
// A zero-value RequestMFSchemeNAV is not usable.
// Construct a RequestMFSchemeNAV with [MutualFundsService.SchemeNAV] and send the request with
// [RequestMFSchemeNAV.Do].
// RequestMFSchemeNAV is safe for concurrent use by multiple goroutines.
type RequestMFSchemeNAV struct {
	client     *Client
	schemeCode string
	from       string
	fromSet    bool
	to         string
	toSet      bool
	limit      int
}

// SchemeNAV builds a [RequestMFSchemeNAV] for daily NAV history of a mutual fund scheme, ordered
// most recent date first.
// schemeCode is the AMFI scheme code (for example, "120503").
// Call [RequestMFSchemeNAV.Do] to send the request.
func (mfs *MutualFundsService) SchemeNAV(schemeCode string) RequestMFSchemeNAV {
	return RequestMFSchemeNAV{
		client:     mfs.getClient(),
		schemeCode: schemeCode,
		limit:      defaultMFSchemeNAVLimit,
	}
}

// From sets the inclusive start date filter in YYYY-MM-DD format.
// When omitted, the API defaults to 1 year ago.
// If date is empty or malformed, [RequestMFSchemeNAV.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfsn RequestMFSchemeNAV) From(date string) RequestMFSchemeNAV {
	rmfsn.from = date
	rmfsn.fromSet = true
	return rmfsn
}

// To sets the inclusive end date filter in YYYY-MM-DD format.
// When omitted, the API defaults to today.
// If date is empty, malformed or earlier than [RequestMFSchemeNAV.From],
// [RequestMFSchemeNAV.Do] returns an error that wraps [ErrInvalidArgument].
func (rmfsn RequestMFSchemeNAV) To(date string) RequestMFSchemeNAV {
	rmfsn.to = date
	rmfsn.toSet = true
	return rmfsn
}

// Limit sets the maximum number of NAV data points to return, from 1 through 5000.
// The default is 400.
func (rmfsn RequestMFSchemeNAV) Limit(limit int) RequestMFSchemeNAV {
	rmfsn.limit = limit
	return rmfsn
}

// queryBuilder validates NAV history parameters and encodes them as URL query values.
func (rmfsn RequestMFSchemeNAV) queryBuilder() (url.Values, error) {
	if err := validateLimit(rmfsn.limit, minMFSchemeNAVLimit, maxMFSchemeNAVLimit, "RequestMFSchemeNAV", "limit"); err != nil {
		return nil, err
	}
	from, to, err := validateDateRange(rmfsn.from, rmfsn.fromSet, rmfsn.to, rmfsn.toSet, "RequestMFSchemeNAV")
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("limit", strconv.Itoa(rmfsn.limit))
	if from != "" {
		params.Set("from", from)
	}
	if to != "" {
		params.Set("to", to)
	}
	return params, nil
}

// Do validates parameters and sends GET /v1/mf/schemes/{scheme_code}/nav.
// If ctx is nil, rmfsn was not constructed with [MutualFundsService.SchemeNAV] or validation fails,
// Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfsn RequestMFSchemeNAV) Do(ctx context.Context) (*MFNAVHistory, error) {
	if rmfsn.client == nil {
		return nil, fmt.Errorf("%w: RequestMFSchemeNAV must be created with Client.MutualFunds.SchemeNAV", ErrInvalidArgument)
	}
	code, err := validatePathSegment(rmfsn.schemeCode, "RequestMFSchemeNAV", "scheme_code")
	if err != nil {
		return nil, err
	}
	params, err := rmfsn.queryBuilder()
	if err != nil {
		return nil, err
	}
	var result MFNAVHistory
	if err := rmfsn.client.makeRequest(ctx, "/v1/mf/schemes/"+code+"/nav", params, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
