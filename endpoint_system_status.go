package bharatstock

import (
	"context"
	"fmt"
)

// RequestStatus builds a request for GET /v1/status.
// A zero-value RequestStatus is not usable.
// Construct a RequestStatus with [SystemService.Status] and send the request with [RequestStatus.Do].
// RequestStatus is safe for concurrent use by multiple goroutines.
type RequestStatus struct {
	client *Client
}

// Status builds a [RequestStatus] for the public health and data-integrity report.
// Call [RequestStatus.Do] to send the request.
func (ss *SystemService) Status() RequestStatus {
	return RequestStatus{client: ss.getClient()}
}

// Do sends GET /v1/status without authentication and omits the X-API-Key header.
// If ctx is nil or rs was not constructed through [Client.System], Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rs RequestStatus) Do(ctx context.Context) (*StatusReport, error) {
	if rs.client == nil {
		return nil, fmt.Errorf("%w: RequestStatus must be created with Client.System.Status", ErrInvalidArgument)
	}
	var report StatusReport
	if err := rs.client.makeRequest(ctx, "/v1/status", nil, false, &report); err != nil {
		return nil, err
	}
	return &report, nil
}
