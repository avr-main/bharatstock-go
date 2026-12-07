package bharatstock

import (
	"context"
	"fmt"
)

// RequestDataSources builds a request for GET /v1/data-sources.
// A zero-value RequestDataSources is not usable.
// Construct a RequestDataSources with [SystemService.DataSources] and send the request with [RequestDataSources.Do].
// RequestDataSources is safe for concurrent use by multiple goroutines.
type RequestDataSources struct {
	client *Client
}

// DataSources builds a [RequestDataSources] for the public data-provenance and attribution register.
// Call [RequestDataSources.Do] to send the request.
func (ss *SystemService) DataSources() RequestDataSources {
	return RequestDataSources{client: ss.getClient()}
}

// Do sends GET /v1/data-sources without authentication and omits the X-API-Key header.
// If ctx is nil or rds was not constructed through [Client.System], Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rds RequestDataSources) Do(ctx context.Context) (*DataSourcesReport, error) {
	if rds.client == nil {
		return nil, fmt.Errorf("%w: RequestDataSources must be created with Client.System.DataSources", ErrInvalidArgument)
	}
	var report DataSourcesReport
	if err := rds.client.makeRequest(ctx, "/v1/data-sources", nil, false, &report); err != nil {
		return nil, err
	}
	return &report, nil
}
