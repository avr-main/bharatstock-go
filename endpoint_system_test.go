package bharatstock_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/avr-main/bharatstock-go"
)

func TestSystemService_Status(t *testing.T) {
	t.Parallel()

	t.Run("public_endpoint_omits_api_key_and_decodes", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/status", nil, false)
			writeJSON(t, w, http.StatusOK, `{
				"status": "operational",
				"summary": "All systems and data pipelines are healthy.",
				"last_verified": "2026-12-08T06:30:00Z",
				"checks_total": 2,
				"checks_passing": 2,
				"checks": [
					{
						"label": "NSE Daily Prices",
						"group": "DATA",
						"category": "prices",
						"status": "passing",
						"detail": "Synced through 2026-12-07",
						"scale": "2,500+ symbols"
					},
					{
						"label": "API Gateway",
						"group": "SYSTEMS",
						"category": "uptime",
						"status": "passing",
						"detail": null,
						"scale": null
					}
				]
			}`)
		})

		got, err := c.System.Status().Do(t.Context())
		if err != nil {
			t.Fatalf("System.Status().Do() unexpected error: %v", err)
		}
		assertEqual(t, "Status", got.Status, "operational")
		assertEqual(t, "Summary", got.Summary, "All systems and data pipelines are healthy.")
		wantTime := time.Date(2026, time.December, 8, 6, 30, 0, 0, time.UTC)
		if got.LastVerified == nil || !got.LastVerified.Equal(wantTime) {
			t.Errorf("LastVerified = %v, want %v", got.LastVerified, wantTime)
		}
		assertEqual(t, "ChecksTotal", got.ChecksTotal, 2)
		assertEqual(t, "ChecksPassing", got.ChecksPassing, 2)
		assertEqual(t, "len(Checks)", len(got.Checks), 2)

		first := got.Checks[0]
		assertEqual(t, "Checks[0].Label", first.Label, "NSE Daily Prices")
		assertEqual(t, "Checks[0].Group", first.Group, "DATA")
		assertEqual(t, "Checks[0].Category", first.Category, "prices")
		assertEqual(t, "Checks[0].Status", first.Status, "passing")
		assertPtrEqual(t, "Checks[0].Detail", first.Detail, "Synced through 2026-12-07")
		assertPtrEqual(t, "Checks[0].Scale", first.Scale, "2,500+ symbols")

		second := got.Checks[1]
		assertEqual(t, "Checks[1].Label", second.Label, "API Gateway")
		assertNilPtr(t, "Checks[1].Detail", second.Detail)
		assertNilPtr(t, "Checks[1].Scale", second.Scale)
	})

	t.Run("null_last_verified", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/status", nil, false)
			writeJSON(t, w, http.StatusOK, `{
				"status": "degraded",
				"summary": "Verification pending.",
				"last_verified": null,
				"checks_total": 0,
				"checks_passing": 0,
				"checks": []
			}`)
		})

		got, err := c.System.Status().Do(t.Context())
		if err != nil {
			t.Fatalf("System.Status().Do() unexpected error: %v", err)
		}
		assertNilPtr(t, "LastVerified", got.LastVerified)
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusServiceUnavailable, `{"detail":"maintenance"}`)
		})

		_, err := c.System.Status().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("System.Status().Do() err = %v, want ErrServer", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.SystemService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStatus{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Status().Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.System.Status().Do(nil)
				return err
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})
}

func TestSystemService_Plans(t *testing.T) {
	t.Parallel()

	t.Run("public_endpoint_omits_api_key_and_decodes", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/plans", nil, false)
			writeJSON(t, w, http.StatusOK, `[
				{
					"code": "free",
					"name": "Free",
					"daily_request_limit": 100,
					"price_inr_per_month": 0
				},
				{
					"code": "developer",
					"name": "Developer",
					"daily_request_limit": 5000,
					"price_inr_per_month": 999.5
				}
			]`)
		})

		got, err := c.System.Plans().Do(t.Context())
		if err != nil {
			t.Fatalf("System.Plans().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(got)", len(got), 2)
		assertEqual(t, "got[0]", got[0], bharatstock.PublicPlan{
			Code: "free", Name: "Free", DailyRequestLimit: 100, PriceINRPerMonth: 0,
		})
		assertEqual(t, "got[1]", got[1], bharatstock.PublicPlan{
			Code: "developer", Name: "Developer", DailyRequestLimit: 5000, PriceINRPerMonth: 999.5,
		})
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusInternalServerError, `{"detail":"db error"}`)
		})

		_, err := c.System.Plans().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("System.Plans().Do() err = %v, want ErrServer", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.SystemService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestPlans{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Plans().Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.System.Plans().Do(nil)
				return err
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})
}

func TestSystemService_DataSources(t *testing.T) {
	t.Parallel()

	t.Run("public_endpoint_omits_api_key_and_decodes", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/data-sources", nil, false)
			writeJSON(t, w, http.StatusOK, `{
				"disclaimer": "All market data is attributed to its respective exchanges and regulators.",
				"sources": [
					{
						"dataset": "Daily Equity Prices",
						"origin": "NSE / BSE",
						"origin_type": "exchange",
						"note": "End-of-day bhavcopy files."
					}
				]
			}`)
		})

		got, err := c.System.DataSources().Do(t.Context())
		if err != nil {
			t.Fatalf("System.DataSources().Do() unexpected error: %v", err)
		}
		assertEqual(t, "Disclaimer", got.Disclaimer, "All market data is attributed to its respective exchanges and regulators.")
		assertEqual(t, "len(Sources)", len(got.Sources), 1)
		assertEqual(t, "Sources[0]", got.Sources[0], bharatstock.DataSource{
			Dataset:    "Daily Equity Prices",
			Origin:     "NSE / BSE",
			OriginType: "exchange",
			Note:       "End-of-day bhavcopy files.",
		})
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusBadGateway, `{"detail":"upstream"}`)
		})

		_, err := c.System.DataSources().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("System.DataSources().Do() err = %v, want ErrServer", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.SystemService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestDataSources{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.DataSources().Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.System.DataSources().Do(nil)
				return err
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})
}
