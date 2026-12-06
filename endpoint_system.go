package bharatstock

import "time"

// SystemService groups public platform status, pricing plan and data-source endpoints.
// A zero-value SystemService is not usable.
// Access SystemService through [Client.System].
// SystemService is safe for concurrent use by multiple goroutines.
type SystemService struct {
	client *Client
}

// getClient returns the underlying [*Client] or nil when ss is nil.
func (ss *SystemService) getClient() *Client {
	if ss == nil {
		return nil
	}
	return ss.client
}

// StatusReport represents the public health and data-integrity report from GET /v1/status.
type StatusReport struct {
	// Status is the overall status of the platform.
	Status string `json:"status"`

	// Summary is a human-readable summary of platform status.
	Summary string `json:"summary"`

	// LastVerified is the timestamp of the last verification run or nil when omitted.
	LastVerified *time.Time `json:"last_verified"`

	// ChecksTotal is the total number of automated checks.
	ChecksTotal int `json:"checks_total"`

	// ChecksPassing is the number of passing automated checks.
	ChecksPassing int `json:"checks_passing"`

	// Checks holds the automated check results.
	Checks []StatusCheck `json:"checks"`
}

// StatusCheck represents one automated check in [StatusReport].
type StatusCheck struct {
	// Label is the human-readable name of the check.
	Label string `json:"label"`

	// Group is the group name for the check.
	Group string `json:"group"`

	// Category is the category name for the check.
	Category string `json:"category"`

	// Status is the check result status.
	Status string `json:"status"`

	// Detail is optional detail text for the check or nil when omitted.
	Detail *string `json:"detail"`

	// Scale is optional scale text for the check or nil when omitted.
	Scale *string `json:"scale"`
}

// PublicPlan represents a publicly listed pricing plan from GET /v1/plans.
type PublicPlan struct {
	// Code is the machine-readable plan code.
	Code string `json:"code"`

	// Name is the display name of the plan.
	Name string `json:"name"`

	// DailyRequestLimit is the maximum number of API requests permitted per day.
	DailyRequestLimit int `json:"daily_request_limit"`

	// PriceINRPerMonth is the monthly plan price in Indian Rupees (INR).
	PriceINRPerMonth float64 `json:"price_inr_per_month"`
}

// DataSourcesReport represents the public data-provenance and attribution register from GET /v1/data-sources.
type DataSourcesReport struct {
	// Disclaimer is the attribution disclaimer text for served datasets.
	Disclaimer string `json:"disclaimer"`

	// Sources lists the attribution entries for served datasets.
	Sources []DataSource `json:"sources"`
}

// DataSource represents one dataset attribution entry in [DataSourcesReport].
type DataSource struct {
	// Dataset is the name of the served dataset.
	Dataset string `json:"dataset"`

	// Origin is the source exchange or organization for the dataset.
	Origin string `json:"origin"`

	// OriginType is the classification of the data origin.
	OriginType string `json:"origin_type"`

	// Note is a supplemental attribution note for the dataset.
	Note string `json:"note"`
}
