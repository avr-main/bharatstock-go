package bharatstock

import (
	"context"
	"fmt"
)

// RequestMFSchemeReturns builds a request for GET /v1/mf/schemes/{scheme_code}/returns.
// A zero-value RequestMFSchemeReturns is not usable.
// Construct a RequestMFSchemeReturns with [MutualFundsService.SchemeReturns] and send the request
// with [RequestMFSchemeReturns.Do].
// RequestMFSchemeReturns is safe for concurrent use by multiple goroutines.
type RequestMFSchemeReturns struct {
	client     *Client
	schemeCode string
}

// SchemeReturns builds a [RequestMFSchemeReturns] for trailing returns computed from the stored
// NAV series of a scheme.
// Returned horizons include 1m, 3m, 6m, 1y, 3y, 5y and since_inception.
// schemeCode is the AMFI scheme code (for example, "120503").
// Call [RequestMFSchemeReturns.Do] to send the request.
func (mfs *MutualFundsService) SchemeReturns(schemeCode string) RequestMFSchemeReturns {
	return RequestMFSchemeReturns{
		client:     mfs.getClient(),
		schemeCode: schemeCode,
	}
}

// Do validates schemeCode and sends GET /v1/mf/schemes/{scheme_code}/returns.
// If ctx is nil, rmfsr was not constructed with [MutualFundsService.SchemeReturns] or schemeCode
// is empty or invalid, Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfsr RequestMFSchemeReturns) Do(ctx context.Context) (*MFSchemeReturns, error) {
	if rmfsr.client == nil {
		return nil, fmt.Errorf("%w: RequestMFSchemeReturns must be created with Client.MutualFunds.SchemeReturns", ErrInvalidArgument)
	}
	code, err := validatePathSegment(rmfsr.schemeCode, "RequestMFSchemeReturns", "scheme_code")
	if err != nil {
		return nil, err
	}
	var result MFSchemeReturns
	if err := rmfsr.client.makeRequest(ctx, "/v1/mf/schemes/"+code+"/returns", nil, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
