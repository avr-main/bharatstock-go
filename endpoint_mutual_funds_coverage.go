package bharatstock

import (
	"context"
	"fmt"
)

// RequestMFCoverage builds a request for GET /v1/mf-coverage.
// A zero-value RequestMFCoverage is not usable.
// Construct a RequestMFCoverage with [MutualFundsService.Coverage] and send the request with
// [RequestMFCoverage.Do].
// RequestMFCoverage is safe for concurrent use by multiple goroutines.
type RequestMFCoverage struct {
	client *Client
}

// Coverage builds a [RequestMFCoverage] for the public mutual fund holdings coverage report listing
// all asset management companies (AMCs) with ingested portfolios.
// Call [RequestMFCoverage.Do] to send the request.
func (mfs *MutualFundsService) Coverage() RequestMFCoverage {
	return RequestMFCoverage{client: mfs.getClient()}
}

// Do sends GET /v1/mf-coverage without authentication and omits the X-API-Key header.
// If ctx is nil or rmfc was not constructed with [MutualFundsService.Coverage], Do returns an error
// that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rmfc RequestMFCoverage) Do(ctx context.Context) (*MFCoverageReport, error) {
	if rmfc.client == nil {
		return nil, fmt.Errorf("%w: RequestMFCoverage must be created with Client.MutualFunds.Coverage", ErrInvalidArgument)
	}
	var report MFCoverageReport
	if err := rmfc.client.makeRequest(ctx, "/v1/mf-coverage", nil, false, &report); err != nil {
		return nil, err
	}
	return &report, nil
}
