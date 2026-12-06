package bharatstock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HTTP sentinel errors match [*APIError] values with [errors.Is].
var (
	// ErrBadRequest indicates invalid request parameters or a validation failure (HTTP 400).
	ErrBadRequest = errors.New("bharatstock: bad request")

	// ErrUnauthorized indicates a missing, invalid or inactive X-API-Key header (HTTP 401).
	ErrUnauthorized = errors.New("bharatstock: unauthorized")

	// ErrForbidden indicates that the BharatStock API denies access to the requested resource or feature (HTTP 403).
	ErrForbidden = errors.New("bharatstock: forbidden")

	// ErrNotFound indicates that the requested resource does not exist (HTTP 404).
	ErrNotFound = errors.New("bharatstock: not found")

	// ErrUnprocessableContent indicates that the server cannot process the request due to validation errors (HTTP 422).
	ErrUnprocessableContent = errors.New("bharatstock: unprocessable content")

	// ErrTooManyRequests indicates that the request exceeds the API rate limit or daily quota (HTTP 429).
	ErrTooManyRequests = errors.New("bharatstock: too many requests")

	// ErrServer indicates a server-side failure in the BharatStock API (HTTP 5xx).
	ErrServer = errors.New("bharatstock: server error")
)

// SDK sentinel errors report local validation or response-size failures and match with [errors.Is].
var (
	// ErrInvalidConfig indicates invalid client configuration (for example, a missing API key or malformed base URL).
	ErrInvalidConfig = errors.New("bharatstock: invalid config")

	// ErrInvalidArgument indicates an invalid method parameter (for example, an empty ticker or out-of-range page size).
	ErrInvalidArgument = errors.New("bharatstock: invalid argument")

	// ErrResponseTooLarge indicates that a 2xx response body exceeds the configured response size limit.
	ErrResponseTooLarge = errors.New("bharatstock: response too large")
)

// APIError represents a non-2xx HTTP response from the BharatStock API.
// Use [errors.As] or [errors.AsType] with [*APIError] to inspect response metadata.
// Use [errors.Is] to match against HTTP sentinel errors ([ErrBadRequest], [ErrUnauthorized],
// [ErrForbidden], [ErrNotFound], [ErrUnprocessableContent], [ErrTooManyRequests], [ErrServer]).
type APIError struct {
	// StatusCode is the HTTP status code from the server.
	StatusCode int

	// Message is a human-readable message from the JSON detail field or the HTTP status text as a fallback.
	Message string

	// Detail holds the raw JSON value of the detail field when present.
	// Using [json.RawMessage] preserves string details and structured HTTP 422 validation arrays.
	Detail json.RawMessage

	// RetryAfter is the parsed Retry-After header duration when the server sends a valid positive value.
	// RetryAfter is zero when no usable Retry-After header is present.
	RetryAfter time.Duration

	// Body holds an independent copy of the raw response body bytes.
	Body []byte
}

// Error implements the error interface and omits request headers and credentials.
// If ae is nil, Error returns "bharatstock: api error (<nil>)".
func (ae *APIError) Error() string {
	if ae == nil {
		return "bharatstock: api error (<nil>)"
	}
	if ae.Message != "" {
		return fmt.Sprintf("bharatstock: api error (status %d): %s", ae.StatusCode, ae.Message)
	}
	return fmt.Sprintf("bharatstock: api error (status %d)", ae.StatusCode)
}

// Is reports whether ae matches a package HTTP sentinel error for [errors.Is].
// If ae is nil, Is returns false.
func (ae *APIError) Is(err error) bool {
	if ae == nil {
		return false
	}
	switch err {
	case ErrBadRequest:
		return ae.StatusCode == http.StatusBadRequest
	case ErrUnauthorized:
		return ae.StatusCode == http.StatusUnauthorized
	case ErrForbidden:
		return ae.StatusCode == http.StatusForbidden
	case ErrNotFound:
		return ae.StatusCode == http.StatusNotFound
	case ErrUnprocessableContent:
		return ae.StatusCode == http.StatusUnprocessableEntity
	case ErrTooManyRequests:
		return ae.StatusCode == http.StatusTooManyRequests
	case ErrServer:
		return ae.StatusCode >= 500 && ae.StatusCode <= 599
	default:
		return false
	}
}

// newAPIError constructs an [*APIError] from an HTTP status code, headers and body.
func newAPIError(statusCode int, headers http.Header, body []byte) *APIError {
	// Clone body so caller mutations cannot affect APIError.Body.
	apiErr := &APIError{
		StatusCode: statusCode,
		Body:       bytes.Clone(body),
	}
	if headers != nil {
		apiErr.RetryAfter = parseRetryAfter(headers.Get("Retry-After"), time.Now())
	}
	var envelope struct {
		Detail json.RawMessage `json:"detail"`
	}
	if len(body) > 0 && json.Unmarshal(body, &envelope) == nil {
		trimmed := bytes.TrimSpace(envelope.Detail)
		if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
			apiErr.Detail = bytes.Clone(trimmed)
			// Decode string details directly. Otherwise, store compact JSON for structured 422 payloads.
			var msg string
			if json.Unmarshal(trimmed, &msg) == nil {
				apiErr.Message = strings.TrimSpace(msg)
			} else {
				var compact bytes.Buffer
				if json.Compact(&compact, trimmed) == nil {
					apiErr.Message = compact.String()
				} else {
					apiErr.Message = string(trimmed)
				}
			}
		}
	}
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(statusCode)
	}
	return apiErr
}

// maxRetryAfterSeconds is the largest integer second value that converts to [time.Duration] without int64 overflow.
const maxRetryAfterSeconds = math.MaxInt64 / int64(time.Second)

// parseRetryAfter parses an HTTP Retry-After header in delta-seconds or HTTP-date format.
// If after is empty, invalid, non-positive, in the past or overflows [time.Duration], parseRetryAfter returns 0.
func parseRetryAfter(after string, now time.Time) time.Duration {
	after = strings.TrimSpace(after)
	if after == "" {
		return 0
	}
	if sec, err := strconv.ParseInt(after, 10, 64); err == nil {
		if sec <= 0 || sec > maxRetryAfterSeconds {
			return 0
		}
		return time.Duration(sec) * time.Second
	}
	if t, err := http.ParseTime(after); err == nil {
		delay := t.Sub(now)
		if delay <= 0 {
			return 0
		}
		return delay
	}
	return 0
}
