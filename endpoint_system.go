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
	Status        string        `json:"status"`         // overall platform status
	Summary       string        `json:"summary"`        // human-readable summary of platform status
	LastVerified  *time.Time    `json:"last_verified"`  // timestamp of the last verification run or nil when unavailable
	ChecksTotal   int           `json:"checks_total"`   // total number of automated checks
	ChecksPassing int           `json:"checks_passing"` // number of passing automated checks
	Checks        []StatusCheck `json:"checks"`         // automated check results across DATA and SYSTEMS groups
}

// StatusCheck represents one automated check in [StatusReport].
type StatusCheck struct {
	Label    string  `json:"label"`    // human-readable check name
	Group    string  `json:"group"`    // check group
	Category string  `json:"category"` // check category
	Status   string  `json:"status"`   // check result status
	Detail   *string `json:"detail"`   // optional detail text for the check or nil when unavailable
	Scale    *string `json:"scale"`    // optional scale text for the check or nil when unavailable
}

// PublicPlan represents a publicly listed pricing plan from GET /v1/plans.
type PublicPlan struct {
	Code              string  `json:"code"`                // machine-readable plan code
	Name              string  `json:"name"`                // public plan name
	DailyRequestLimit int     `json:"daily_request_limit"` // maximum API requests permitted per day
	PriceINRPerMonth  float64 `json:"price_inr_per_month"` // monthly plan price in INR
}

// DataSourcesReport represents the public data-provenance and attribution register from GET /v1/data-sources.
type DataSourcesReport struct {
	Disclaimer string       `json:"disclaimer"` // attribution disclaimer text for served datasets
	Sources    []DataSource `json:"sources"`    // attribution entries for served datasets
}

// DataSource represents one dataset attribution entry in [DataSourcesReport].
type DataSource struct {
	Dataset    string `json:"dataset"`     // name of the served dataset
	Origin     string `json:"origin"`      // source exchange or organization for the dataset
	OriginType string `json:"origin_type"` // classification of the data origin
	Note       string `json:"note"`        // supplemental attribution note for the dataset
}
