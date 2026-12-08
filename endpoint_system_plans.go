package bharatstock

import (
	"context"
	"fmt"
)

// RequestPlans builds a request for GET /v1/plans.
// A zero-value RequestPlans is not usable.
// Construct a RequestPlans with [SystemService.Plans] and send the request with [RequestPlans.Do].
// RequestPlans is safe for concurrent use by multiple goroutines.
type RequestPlans struct {
	client *Client
}

// Plans builds a [RequestPlans] for the public list of pricing plans.
// Call [RequestPlans.Do] to send the request.
func (ss *SystemService) Plans() RequestPlans {
	return RequestPlans{client: ss.getClient()}
}

// Do sends GET /v1/plans without authentication and omits the X-API-Key header.
// If ctx is nil or rp was not constructed through [Client.System], Do returns an error that wraps [ErrInvalidArgument].
// Non-2xx responses return an [*APIError].
// If a 2xx response body is larger than the configured size limit, Do returns an error that wraps [ErrResponseTooLarge].
func (rp RequestPlans) Do(ctx context.Context) ([]PublicPlan, error) {
	if rp.client == nil {
		return nil, fmt.Errorf("%w: RequestPlans must be created with Client.System.Plans", ErrInvalidArgument)
	}
	var plans []PublicPlan
	if err := rp.client.makeRequest(ctx, "/v1/plans", nil, false, &plans); err != nil {
		return nil, err
	}
	return plans, nil
}
