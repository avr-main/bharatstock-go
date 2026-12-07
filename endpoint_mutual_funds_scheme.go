package bharatstock

import (
	"context"
	"fmt"
)

// RequestMFScheme builds a request for GET /v1/mf/schemes/{scheme_code}.
// A zero-value RequestMFScheme is not usable.
// Construct a RequestMFScheme with [MutualFundsService.Scheme] and send the request with
// [RequestMFScheme.Do].
// RequestMFScheme is safe for concurrent use by multiple goroutines.
type RequestMFScheme struct {
	client     *Client
	schemeCode string
}

// Scheme builds a [RequestMFScheme] for identity metadata, latest NAV and latest NAV date of one
// mutual fund scheme.
// schemeCode is the AMFI scheme code (for example, "120503").
// Call [RequestMFScheme.Do] to send the request.
func (mfs *MutualFundsService) Scheme(schemeCode string) RequestMFScheme {
	return RequestMFScheme{
		client:     mfs.getClient(),
		schemeCode: schemeCode,
	}
}

// Do validates schemeCode and sends GET /v1/mf/schemes/{scheme_code}.
// If ctx is nil, rmfs was not constructed with [MutualFundsService.Scheme] or schemeCode is empty
// or invalid, Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfs RequestMFScheme) Do(ctx context.Context) (*MFScheme, error) {
	if rmfs.client == nil {
		return nil, fmt.Errorf("%w: RequestMFScheme must be created with Client.MutualFunds.Scheme", ErrInvalidArgument)
	}
	code, err := validatePathSegment(rmfs.schemeCode, "RequestMFScheme", "scheme_code")
	if err != nil {
		return nil, err
	}
	var result MFScheme
	if err := rmfs.client.makeRequest(ctx, "/v1/mf/schemes/"+code, nil, true, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
