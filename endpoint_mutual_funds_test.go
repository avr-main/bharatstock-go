package bharatstock_test

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/avr-main/bharatstock-go"
)

func TestMutualFundsService_Schemes_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/schemes", url.Values{
				"limit":  {"50"},
				"offset": {"0"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"scheme_code": "120503",
						"scheme_name": "Axis ELSS Tax Saver Fund - Direct Plan - Growth",
						"amc_name": "Axis Mutual Fund",
						"category": "ELSS",
						"plan": "Direct",
						"option": "Growth",
						"isin_growth": "INF846K01EW2",
						"isin_div_reinvest": null,
						"latest_nav": null,
						"latest_nav_date": null
					},
					{
						"scheme_code": "120504",
						"scheme_name": "Legacy Scheme",
						"amc_name": null,
						"category": null,
						"plan": null,
						"option": null,
						"isin_growth": null,
						"isin_div_reinvest": "INF846K01EX0",
						"latest_nav": null,
						"latest_nav_date": null
					}
				],
				"count": 2,
				"total": 2,
				"limit": 50,
				"offset": 0
			}`)
		})

		got, err := c.MutualFunds.Schemes().Do(t.Context())
		if err != nil {
			t.Fatalf("MutualFunds.Schemes().Do() unexpected error: %v", err)
		}
		assertEqual(t, "Count", got.Count, 2)
		assertEqual(t, "Total", got.Total, 2)
		assertEqual(t, "len(Data)", len(got.Data), 2)

		first := got.Data[0]
		assertEqual(t, "Data[0].SchemeCode", first.SchemeCode, "120503")
		assertEqual(t, "Data[0].SchemeName", first.SchemeName, "Axis ELSS Tax Saver Fund - Direct Plan - Growth")
		assertPtrEqual(t, "Data[0].AMCName", first.AMCName, "Axis Mutual Fund")
		assertPtrEqual(t, "Data[0].Category", first.Category, "ELSS")
		assertPtrEqual(t, "Data[0].Plan", first.Plan, "Direct")
		assertPtrEqual(t, "Data[0].Option", first.Option, "Growth")
		assertPtrEqual(t, "Data[0].ISINGrowth", first.ISINGrowth, "INF846K01EW2")
		assertNilPtr(t, "Data[0].ISINDivReinvest", first.ISINDivReinvest)
		assertNilPtr(t, "Data[0].LatestNAV", first.LatestNAV)
		assertNilPtr(t, "Data[0].LatestNAVDate", first.LatestNAVDate)

		second := got.Data[1]
		assertEqual(t, "Data[1].SchemeCode", second.SchemeCode, "120504")
		assertNilPtr(t, "Data[1].AMCName", second.AMCName)
		assertPtrEqual(t, "Data[1].ISINDivReinvest", second.ISINDivReinvest, "INF846K01EX0")
	})

	t.Run("all_filters_trimmed_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/mf/schemes", url.Values{
					"q":        {"Flexi"},
					"amc":      {"Parag Parikh"},
					"category": {"Flexi Cap"},
					"plan":     {"Direct"},
					"option":   {"Growth"},
					"isin":     {"INF879O01027"},
					"limit":    {"500"},
					"offset":   {"25"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/mf/schemes", url.Values{
					"limit":  {"50"},
					"offset": {"0"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"count":0,"total":0,"limit":50,"offset":0}`)
		})

		base := c.MutualFunds.Schemes()
		derived := base.
			Query("  Flexi  ").
			AMC("  Parag Parikh ").
			Category(" Flexi Cap ").
			Plan(" Direct ").
			Option(" Growth ").
			ISIN(" INF879O01027 ").
			Limit(500).
			Offset(25)

		if _, err := derived.Do(t.Context()); err != nil {
			t.Fatalf("derived Schemes().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Schemes().Do() unexpected error: %v", err)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(2))
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusUnauthorized, `{"detail":"invalid api key"}`)
		})

		_, err := c.MutualFunds.Schemes().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrUnauthorized) {
			t.Fatalf("Schemes().Do() err = %v, want ErrUnauthorized", err)
		}
	})
}

func TestMutualFundsService_Schemes_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.MutualFundsService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFSchemes{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.Schemes().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.MutualFunds.Schemes().Do(nil)
			return err
		}},
		{name: "limit_zero", call: func() error { _, err := c.MutualFunds.Schemes().Limit(0).Do(t.Context()); return err }},
		{name: "limit_above_max", call: func() error { _, err := c.MutualFunds.Schemes().Limit(501).Do(t.Context()); return err }},
		{name: "offset_negative", call: func() error { _, err := c.MutualFunds.Schemes().Offset(-1).Do(t.Context()); return err }},
		{name: "empty_query", call: func() error { _, err := c.MutualFunds.Schemes().Query("  ").Do(t.Context()); return err }},
		{name: "empty_amc", call: func() error { _, err := c.MutualFunds.Schemes().AMC("").Do(t.Context()); return err }},
		{name: "empty_category", call: func() error { _, err := c.MutualFunds.Schemes().Category(" \t ").Do(t.Context()); return err }},
		{name: "empty_plan", call: func() error { _, err := c.MutualFunds.Schemes().Plan("").Do(t.Context()); return err }},
		{name: "empty_option", call: func() error { _, err := c.MutualFunds.Schemes().Option(" ").Do(t.Context()); return err }},
		{name: "empty_isin", call: func() error { _, err := c.MutualFunds.Schemes().ISIN("").Do(t.Context()); return err }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
				t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
			}
		})
	}
}

func TestMutualFundsService_Schemes_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_limit_and_advances_offset_by_received_count", func(t *testing.T) {
		t.Parallel()

		var offsets []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			off := r.URL.Query().Get("offset")
			offsets = append(offsets, off)
			assertRequest(t, r, "/v1/mf/schemes", url.Values{
				"plan":   {"Direct"},
				"limit":  {"500"},
				"offset": {off},
			}, true)

			if off == "5" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_code":"101","scheme_name":"S1"},{"scheme_code":"102","scheme_name":"S2"}],"count":2,"total":8,"limit":500,"offset":5}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_code":"103","scheme_name":"S3"}],"count":1,"total":8,"limit":500,"offset":7}`)
		})

		var codes []string
		for item, err := range c.MutualFunds.Schemes().Plan("Direct").Offset(5).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Schemes().Iter() unexpected error: %v", err)
			}
			codes = append(codes, item.SchemeCode)
		}
		if !slices.Equal(codes, []string{"101", "102", "103"}) {
			t.Errorf("Iter() scheme codes = %v, want [101 102 103]", codes)
		}
		if !slices.Equal(offsets, []string{"5", "7"}) {
			t.Errorf("Iter() offsets = %v, want [5 7]", offsets)
		}
	})

	t.Run("iter_respects_explicit_limit_and_early_break", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			assertRequest(t, r, "/v1/mf/schemes", url.Values{
				"limit":  {"10"},
				"offset": {"0"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_code":"101","scheme_name":"S1"},{"scheme_code":"102","scheme_name":"S2"}],"count":2,"total":20,"limit":10,"offset":0}`)
		})

		var codes []string
		for item, err := range c.MutualFunds.Schemes().Limit(10).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Schemes().Iter() unexpected error: %v", err)
			}
			codes = append(codes, item.SchemeCode)
			break
		}
		if !slices.Equal(codes, []string{"101"}) {
			t.Errorf("Iter() early break = %v, want [101]", codes)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(1))
	})

	t.Run("all_overrides_offset_and_limit", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/mf/schemes", url.Values{
					"limit":  {"500"},
					"offset": {"0"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_code":"1","scheme_name":"A"}],"count":1,"total":2,"limit":500,"offset":0}`)
			case 2:
				assertRequest(t, r, "/v1/mf/schemes", url.Values{
					"limit":  {"500"},
					"offset": {"1"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_code":"2","scheme_name":"B"}],"count":1,"total":2,"limit":500,"offset":1}`)
			}
		})

		items, err := c.MutualFunds.Schemes().Offset(50).Limit(10).All(t.Context())
		if err != nil {
			t.Fatalf("Schemes().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].SchemeCode", items[0].SchemeCode, "1")
		assertEqual(t, "items[1].SchemeCode", items[1].SchemeCode, "2")
	})

	t.Run("all_discards_partial_results_on_error", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_code":"1","scheme_name":"A"}],"count":1,"total":2,"limit":500,"offset":0}`)
				return
			}
			writeJSON(t, w, http.StatusInternalServerError, `{"detail":"db error"}`)
		})

		items, err := c.MutualFunds.Schemes().All(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("Schemes().All() err = %v, want ErrServer", err)
		}
		if items != nil {
			t.Errorf("Schemes().All() items = %v, want nil on error", items)
		}
	})
}

func TestMutualFundsService_Scheme(t *testing.T) {
	t.Parallel()

	t.Run("success_with_latest_nav_and_path_escaping", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/schemes/120503", nil, true)
			writeJSON(t, w, http.StatusOK, `{
				"scheme_code": "120503",
				"scheme_name": "Axis ELSS Tax Saver Fund - Direct Plan - Growth",
				"amc_name": "Axis Mutual Fund",
				"category": "ELSS",
				"plan": "Direct",
				"option": "Growth",
				"isin_growth": "INF846K01EW2",
				"isin_div_reinvest": null,
				"latest_nav": 98.4512,
				"latest_nav_date": "2026-12-04"
			}`)
		})

		got, err := c.MutualFunds.Scheme("  120503  ").Do(t.Context())
		if err != nil {
			t.Fatalf("MutualFunds.Scheme().Do() unexpected error: %v", err)
		}
		assertEqual(t, "SchemeCode", got.SchemeCode, "120503")
		assertEqual(t, "SchemeName", got.SchemeName, "Axis ELSS Tax Saver Fund - Direct Plan - Growth")
		assertPtrEqual(t, "LatestNAV", got.LatestNAV, 98.4512)
		assertPtrEqual(t, "LatestNAVDate", got.LatestNAVDate, "2026-12-04")
		assertNilPtr(t, "ISINDivReinvest", got.ISINDivReinvest)
	})

	t.Run("api_not_found", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusNotFound, `{"detail":"scheme not found"}`)
		})

		_, err := c.MutualFunds.Scheme("999999").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrNotFound) {
			t.Fatalf("Scheme().Do() err = %v, want ErrNotFound", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.MutualFundsService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFScheme{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Scheme("120503").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.MutualFunds.Scheme("120503").Do(nil)
				return err
			}},
			{name: "empty_code", call: func() error { _, err := c.MutualFunds.Scheme("").Do(t.Context()); return err }},
			{name: "dot_code", call: func() error { _, err := c.MutualFunds.Scheme(".").Do(t.Context()); return err }},
			{name: "double_dot_code", call: func() error { _, err := c.MutualFunds.Scheme("..").Do(t.Context()); return err }},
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

func TestMutualFundsService_SchemeReturns(t *testing.T) {
	t.Parallel()

	t.Run("success_with_nullable_horizons", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/schemes/120503/returns", nil, true)
			writeJSON(t, w, http.StatusOK, `{
				"scheme_code": "120503",
				"scheme_name": "Axis ELSS Tax Saver Fund - Direct Plan - Growth",
				"as_of": "2026-12-04",
				"latest_nav": 98.4512,
				"inception_date": "2013-01-01",
				"returns_pct": {
					"1m": 2.15,
					"1y": 18.42,
					"5y": null,
					"since_inception": 16.8
				}
			}`)
		})

		got, err := c.MutualFunds.SchemeReturns(" 120503 ").Do(t.Context())
		if err != nil {
			t.Fatalf("MutualFunds.SchemeReturns().Do() unexpected error: %v", err)
		}
		assertEqual(t, "SchemeCode", got.SchemeCode, "120503")
		assertEqual(t, "SchemeName", got.SchemeName, "Axis ELSS Tax Saver Fund - Direct Plan - Growth")
		assertPtrEqual(t, "AsOf", got.AsOf, "2026-12-04")
		assertPtrEqual(t, "LatestNAV", got.LatestNAV, 98.4512)
		assertPtrEqual(t, "InceptionDate", got.InceptionDate, "2013-01-01")
		assertPtrEqual(t, "ReturnsPct[1m]", got.ReturnsPct["1m"], 2.15)
		assertPtrEqual(t, "ReturnsPct[1y]", got.ReturnsPct["1y"], 18.42)
		assertPtrEqual(t, "ReturnsPct[since_inception]", got.ReturnsPct["since_inception"], 16.8)

		fiveYr, ok := got.ReturnsPct["5y"]
		if !ok {
			t.Errorf("ReturnsPct[\"5y\"] missing from map, want key present with nil value")
		}
		assertNilPtr(t, "ReturnsPct[5y]", fiveYr)
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusNotFound, `{"detail":"scheme not found"}`)
		})

		_, err := c.MutualFunds.SchemeReturns("999999").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrNotFound) {
			t.Fatalf("SchemeReturns().Do() err = %v, want ErrNotFound", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.MutualFundsService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFSchemeReturns{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.SchemeReturns("120503").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.MutualFunds.SchemeReturns("120503").Do(nil)
				return err
			}},
			{name: "empty_code", call: func() error { _, err := c.MutualFunds.SchemeReturns("   ").Do(t.Context()); return err }},
			{name: "double_dot_code", call: func() error { _, err := c.MutualFunds.SchemeReturns("..").Do(t.Context()); return err }},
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

func TestMutualFundsService_SchemeNAV(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/schemes/120503/nav", url.Values{
				"limit": {"400"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"scheme_code": "120503",
				"scheme_name": "Axis ELSS Tax Saver Fund - Direct Plan - Growth",
				"from": "2025-12-04",
				"to": "2026-12-04",
				"count": 2,
				"data": [
					{"date": "2026-12-04", "nav": 98.4512},
					{"date": "2026-12-03", "nav": null}
				]
			}`)
		})

		got, err := c.MutualFunds.SchemeNAV("120503").Do(t.Context())
		if err != nil {
			t.Fatalf("MutualFunds.SchemeNAV().Do() unexpected error: %v", err)
		}
		assertEqual(t, "SchemeCode", got.SchemeCode, "120503")
		assertPtrEqual(t, "From", got.From, "2025-12-04")
		assertPtrEqual(t, "To", got.To, "2026-12-04")
		assertEqual(t, "Count", got.Count, 2)
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertEqual(t, "Data[0].Date", got.Data[0].Date, "2026-12-04")
		assertPtrEqual(t, "Data[0].NAV", got.Data[0].NAV, 98.4512)
		assertEqual(t, "Data[1].Date", got.Data[1].Date, "2026-12-03")
		assertNilPtr(t, "Data[1].NAV", got.Data[1].NAV)
	})

	t.Run("date_range_limit_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/mf/schemes/120503/nav", url.Values{
					"from":  {"2024-01-01"},
					"to":    {"2026-12-04"},
					"limit": {"5000"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/mf/schemes/120503/nav", url.Values{
					"limit": {"400"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"scheme_code":"120503","scheme_name":"Axis","from":null,"to":null,"count":0,"data":[]}`)
		})

		base := c.MutualFunds.SchemeNAV("120503")
		if _, err := base.From(" 2024-01-01 ").To(" 2026-12-04 ").Limit(5000).Do(t.Context()); err != nil {
			t.Fatalf("derived SchemeNAV().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base SchemeNAV().Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.MutualFundsService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFSchemeNAV{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.SchemeNAV("120503").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.MutualFunds.SchemeNAV("120503").Do(nil)
				return err
			}},
			{name: "empty_code", call: func() error { _, err := c.MutualFunds.SchemeNAV("").Do(t.Context()); return err }},
			{name: "dot_code", call: func() error { _, err := c.MutualFunds.SchemeNAV(".").Do(t.Context()); return err }},
			{name: "limit_zero", call: func() error { _, err := c.MutualFunds.SchemeNAV("120503").Limit(0).Do(t.Context()); return err }},
			{name: "limit_above_max", call: func() error { _, err := c.MutualFunds.SchemeNAV("120503").Limit(5001).Do(t.Context()); return err }},
			{name: "invalid_from", call: func() error { _, err := c.MutualFunds.SchemeNAV("120503").From("2026-08").Do(t.Context()); return err }},
			{name: "invalid_to", call: func() error { _, err := c.MutualFunds.SchemeNAV("120503").To("bad").Do(t.Context()); return err }},
			{name: "from_after_to", call: func() error {
				_, err := c.MutualFunds.SchemeNAV("120503").From("2026-12-05").To("2026-12-04").Do(t.Context())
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

func TestMutualFundsService_Portfolios_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/portfolios", url.Values{
				"limit":  {"50"},
				"offset": {"0"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"scheme_name": "Axis Flexi Cap Fund",
						"fund_house": "Axis Mutual Fund",
						"first_month": "2018-04",
						"latest_month": "2026-11",
						"months_held": 104,
						"holding_count": 72,
						"former_names": [
							{
								"name": "Axis Multicap Fund",
								"last_portfolio_date": "2021-01-31"
							}
						]
					},
					{
						"scheme_name": "New Launch Fund",
						"fund_house": "HDFC Mutual Fund",
						"first_month": null,
						"latest_month": null,
						"months_held": 0,
						"holding_count": 0,
						"former_names": []
					}
				],
				"count": 2,
				"total": 2,
				"limit": 50,
				"offset": 0
			}`)
		})

		got, err := c.MutualFunds.Portfolios().Do(t.Context())
		if err != nil {
			t.Fatalf("MutualFunds.Portfolios().Do() unexpected error: %v", err)
		}
		assertEqual(t, "Count", got.Count, 2)
		assertEqual(t, "Total", got.Total, 2)
		assertEqual(t, "len(Data)", len(got.Data), 2)

		first := got.Data[0]
		assertEqual(t, "Data[0].SchemeName", first.SchemeName, "Axis Flexi Cap Fund")
		assertEqual(t, "Data[0].FundHouse", first.FundHouse, "Axis Mutual Fund")
		assertPtrEqual(t, "Data[0].FirstMonth", first.FirstMonth, "2018-04")
		assertPtrEqual(t, "Data[0].LatestMonth", first.LatestMonth, "2026-11")
		assertEqual(t, "Data[0].MonthsHeld", first.MonthsHeld, 104)
		assertEqual(t, "Data[0].HoldingCount", first.HoldingCount, 72)
		assertEqual(t, "len(Data[0].FormerNames)", len(first.FormerNames), 1)
		assertEqual(t, "FormerNames[0].Name", first.FormerNames[0].Name, "Axis Multicap Fund")
		assertPtrEqual(t, "FormerNames[0].LastPortfolioDate", first.FormerNames[0].LastPortfolioDate, "2021-01-31")

		assertNilPtr(t, "Data[1].FirstMonth", got.Data[1].FirstMonth)
		assertNilPtr(t, "Data[1].LatestMonth", got.Data[1].LatestMonth)
		assertEqual(t, "Data[1].MonthsHeld", got.Data[1].MonthsHeld, 0)
	})

	t.Run("filters_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/mf/portfolios", url.Values{
					"q":          {"flexi"},
					"fund_house": {"HDFC"},
					"limit":      {"200"},
					"offset":     {"10"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/mf/portfolios", url.Values{
					"limit":  {"50"},
					"offset": {"0"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"count":0,"total":0,"limit":50,"offset":0}`)
		})

		base := c.MutualFunds.Portfolios()
		if _, err := base.Query(" flexi ").FundHouse(" HDFC ").Limit(200).Offset(10).Do(t.Context()); err != nil {
			t.Fatalf("derived Portfolios().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Portfolios().Do() unexpected error: %v", err)
		}
	})
}

func TestMutualFundsService_Portfolios_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.MutualFundsService

	for _, tc := range []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFPortfolios{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.Portfolios().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.MutualFunds.Portfolios().Do(nil)
			return err
		}},
		{name: "limit_zero", call: func() error { _, err := c.MutualFunds.Portfolios().Limit(0).Do(t.Context()); return err }},
		{name: "limit_above_max", call: func() error { _, err := c.MutualFunds.Portfolios().Limit(201).Do(t.Context()); return err }},
		{name: "offset_negative", call: func() error { _, err := c.MutualFunds.Portfolios().Offset(-1).Do(t.Context()); return err }},
		{name: "empty_query", call: func() error { _, err := c.MutualFunds.Portfolios().Query("   ").Do(t.Context()); return err }},
		{name: "empty_fund_house", call: func() error { _, err := c.MutualFunds.Portfolios().FundHouse("").Do(t.Context()); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
				t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
			}
		})
	}
}

func TestMutualFundsService_Portfolios_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_limit_to_200", func(t *testing.T) {
		t.Parallel()

		var offsets []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			off := r.URL.Query().Get("offset")
			offsets = append(offsets, off)
			assertRequest(t, r, "/v1/mf/portfolios", url.Values{
				"fund_house": {"Axis"},
				"limit":      {"200"},
				"offset":     {off},
			}, true)

			if off == "2" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_name":"F1","fund_house":"Axis","holding_count":10}],"count":1,"total":4,"limit":200,"offset":2}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_name":"F2","fund_house":"Axis","holding_count":20}],"count":1,"total":4,"limit":200,"offset":3}`)
		})

		var names []string
		for item, err := range c.MutualFunds.Portfolios().FundHouse("Axis").Offset(2).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Portfolios().Iter() unexpected error: %v", err)
			}
			names = append(names, item.SchemeName)
		}
		if !slices.Equal(names, []string{"F1", "F2"}) {
			t.Errorf("Iter() names = %v, want [F1 F2]", names)
		}
		if !slices.Equal(offsets, []string{"2", "3"}) {
			t.Errorf("Iter() offsets = %v, want [2 3]", offsets)
		}
	})

	t.Run("all_overrides_offset_and_limit", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/mf/portfolios", url.Values{
					"limit":  {"200"},
					"offset": {"0"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_name":"F1","fund_house":"Axis","holding_count":10}],"count":1,"total":2,"limit":200,"offset":0}`)
			case 2:
				assertRequest(t, r, "/v1/mf/portfolios", url.Values{
					"limit":  {"200"},
					"offset": {"1"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"scheme_name":"F2","fund_house":"Axis","holding_count":20}],"count":1,"total":2,"limit":200,"offset":1}`)
			}
		})

		items, err := c.MutualFunds.Portfolios().Offset(15).Limit(5).All(t.Context())
		if err != nil {
			t.Fatalf("Portfolios().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].SchemeName", items[0].SchemeName, "F1")
		assertEqual(t, "items[1].SchemeName", items[1].SchemeName, "F2")
	})
}

func TestMutualFundsService_PortfolioHoldings_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_path_escaping_metadata_and_holdings_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/portfolios/Axis%20Flexi%20Cap%20Fund/holdings", url.Values{
				"page":      {"1"},
				"page_size": {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"scheme_name": "Axis Flexi Cap Fund",
				"resolved_from": "Axis Multicap Fund",
				"renamed_to": null,
				"former_names": [
					{"name": "Axis Multicap Fund", "last_portfolio_date": "2021-01-31"}
				],
				"fund_house": "Axis Mutual Fund",
				"portfolio_date": "2026-11-01",
				"restated_on": "2026-11-12",
				"published_at": "2026-11-09",
				"disclosure_deadline": "2026-12-10",
				"coverage_pct": 99.85,
				"expense_ratio": {
					"month": "2026-11",
					"as_of": "2026-11-30",
					"basis": "ber",
					"regular": {
						"base_expense_ratio": 1.51,
						"brokerage_cost": 0.1,
						"transaction_cost": 0.01,
						"statutory_levies": 0.46,
						"total_expense_ratio": 2.08
					},
					"direct": {
						"base_expense_ratio": 0.41,
						"brokerage_cost": 0.1,
						"transaction_cost": 0.01,
						"statutory_levies": 0.28,
						"total_expense_ratio": 0.8
					}
				},
				"data": [
					{
						"symbol": "HDFCBANK",
						"company_name": "HDFC Bank Ltd",
						"isin": "INE040A01034",
						"instrument_type": "EQUITY",
						"sector": "Financial Services",
						"industry": "Banks",
						"quantity": 1250000.5,
						"market_value_cr": 215.75,
						"pct_of_aum": 8.42,
						"quantity_change": 50000
					},
					{
						"symbol": null,
						"company_name": "TREPS / Reverse Repo",
						"isin": null,
						"instrument_type": "CASH",
						"sector": null,
						"industry": null,
						"quantity": null,
						"market_value_cr": 42.1,
						"pct_of_aum": 1.64,
						"quantity_change": null
					}
				],
				"pagination": {
					"page": 1,
					"page_size": 50,
					"total_items": 2,
					"total_pages": 1
				}
			}`)
		})

		got, err := c.MutualFunds.PortfolioHoldings("  Axis Flexi Cap Fund  ").Do(t.Context())
		if err != nil {
			t.Fatalf("PortfolioHoldings().Do() unexpected error: %v", err)
		}
		assertEqual(t, "SchemeName", got.SchemeName, "Axis Flexi Cap Fund")
		assertPtrEqual(t, "ResolvedFrom", got.ResolvedFrom, "Axis Multicap Fund")
		assertNilPtr(t, "RenamedTo", got.RenamedTo)
		assertEqual(t, "len(FormerNames)", len(got.FormerNames), 1)
		assertPtrEqual(t, "FundHouse", got.FundHouse, "Axis Mutual Fund")
		assertPtrEqual(t, "PortfolioDate", got.PortfolioDate, "2026-11-01")
		assertPtrEqual(t, "RestatedOn", got.RestatedOn, "2026-11-12")
		assertPtrEqual(t, "PublishedAt", got.PublishedAt, "2026-11-09")
		assertPtrEqual(t, "DisclosureDeadline", got.DisclosureDeadline, "2026-12-10")
		assertPtrEqual(t, "CoveragePct", got.CoveragePct, 99.85)
		if got.ExpenseRatio == nil {
			t.Fatal("ExpenseRatio = nil, want non-nil")
		}
		assertEqual(t, "ExpenseRatio.Month", got.ExpenseRatio.Month, "2026-11")
		assertEqual(t, "ExpenseRatio.AsOf", got.ExpenseRatio.AsOf, "2026-11-30")
		assertEqual(t, "ExpenseRatio.Basis", got.ExpenseRatio.Basis, "ber")
		if got.ExpenseRatio.Regular == nil {
			t.Fatal("ExpenseRatio.Regular = nil, want non-nil")
		}
		assertPtrEqual(t, "ExpenseRatio.Regular.BaseExpenseRatio", got.ExpenseRatio.Regular.BaseExpenseRatio, 1.51)
		assertPtrEqual(t, "ExpenseRatio.Regular.BrokerageCost", got.ExpenseRatio.Regular.BrokerageCost, 0.1)
		assertPtrEqual(t, "ExpenseRatio.Regular.TransactionCost", got.ExpenseRatio.Regular.TransactionCost, 0.01)
		assertPtrEqual(t, "ExpenseRatio.Regular.StatutoryLevies", got.ExpenseRatio.Regular.StatutoryLevies, 0.46)
		assertPtrEqual(t, "ExpenseRatio.Regular.TotalExpenseRatio", got.ExpenseRatio.Regular.TotalExpenseRatio, 2.08)
		if got.ExpenseRatio.Direct == nil {
			t.Fatal("ExpenseRatio.Direct = nil, want non-nil")
		}
		assertPtrEqual(t, "ExpenseRatio.Direct.BaseExpenseRatio", got.ExpenseRatio.Direct.BaseExpenseRatio, 0.41)
		assertPtrEqual(t, "ExpenseRatio.Direct.BrokerageCost", got.ExpenseRatio.Direct.BrokerageCost, 0.1)
		assertPtrEqual(t, "ExpenseRatio.Direct.TransactionCost", got.ExpenseRatio.Direct.TransactionCost, 0.01)
		assertPtrEqual(t, "ExpenseRatio.Direct.StatutoryLevies", got.ExpenseRatio.Direct.StatutoryLevies, 0.28)
		assertPtrEqual(t, "ExpenseRatio.Direct.TotalExpenseRatio", got.ExpenseRatio.Direct.TotalExpenseRatio, 0.8)
		assertEqual(t, "Pagination", got.Pagination, bharatstock.Pagination{
			Page: 1, PageSize: 50, TotalItems: 2, TotalPages: 1,
		})

		assertEqual(t, "len(Data)", len(got.Data), 2)
		eq := got.Data[0]
		assertPtrEqual(t, "Data[0].Symbol", eq.Symbol, "HDFCBANK")
		assertEqual(t, "Data[0].CompanyName", eq.CompanyName, "HDFC Bank Ltd")
		assertPtrEqual(t, "Data[0].ISIN", eq.ISIN, "INE040A01034")
		assertPtrEqual(t, "Data[0].InstrumentType", eq.InstrumentType, "EQUITY")
		assertPtrEqual(t, "Data[0].Sector", eq.Sector, "Financial Services")
		assertPtrEqual(t, "Data[0].Industry", eq.Industry, "Banks")
		assertPtrEqual(t, "Data[0].Quantity", eq.Quantity, 1250000.5)
		assertPtrEqual(t, "Data[0].MarketValueCr", eq.MarketValueCr, 215.75)
		assertPtrEqual(t, "Data[0].PctOfAUM", eq.PctOfAUM, 8.42)
		assertPtrEqual(t, "Data[0].QuantityChange", eq.QuantityChange, 50000.0)

		cash := got.Data[1]
		assertNilPtr(t, "Data[1].Symbol", cash.Symbol)
		assertEqual(t, "Data[1].CompanyName", cash.CompanyName, "TREPS / Reverse Repo")
		assertNilPtr(t, "Data[1].ISIN", cash.ISIN)
		assertPtrEqual(t, "Data[1].InstrumentType", cash.InstrumentType, "CASH")
		assertNilPtr(t, "Data[1].Sector", cash.Sector)
		assertNilPtr(t, "Data[1].Industry", cash.Industry)
		assertNilPtr(t, "Data[1].Quantity", cash.Quantity)
		assertNilPtr(t, "Data[1].QuantityChange", cash.QuantityChange)
	})

	t.Run("month_filter_unknown_scheme_200_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/mf/portfolios/Old%2FFund/holdings", url.Values{
					"month":     {"2020-12"},
					"page":      {"2"},
					"page_size": {"100"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{
					"scheme_name": "Old/Fund",
					"resolved_from": null,
					"renamed_to": "New Fund",
					"former_names": [],
					"fund_house": null,
					"portfolio_date": null,
					"restated_on": null,
					"published_at": null,
					"disclosure_deadline": null,
					"coverage_pct": null,
					"expense_ratio": null,
					"data": [],
					"pagination": {"page": 2, "page_size": 100, "total_items": 0, "total_pages": 0}
				}`)
				return
			}
			assertRequest(t, r, "/v1/mf/portfolios/Old%2FFund/holdings", url.Values{
				"page":      {"1"},
				"page_size": {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"scheme_name":"Old/Fund","data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.MutualFunds.PortfolioHoldings("Old/Fund")
		got, err := base.Month(" 2020-12 ").Page(2).PageSize(100).Do(t.Context())
		if err != nil {
			t.Fatalf("derived PortfolioHoldings().Do() unexpected error: %v", err)
		}
		assertPtrEqual(t, "RenamedTo", got.RenamedTo, "New Fund")
		assertNilPtr(t, "PortfolioDate", got.PortfolioDate)
		assertNilPtr(t, "CoveragePct", got.CoveragePct)
		assertNilPtr(t, "ExpenseRatio", got.ExpenseRatio)
		assertEqual(t, "len(Data)", len(got.Data), 0)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base PortfolioHoldings().Do() unexpected error: %v", err)
		}
	})

	t.Run("expense_ratio_base_ter_partial_plan_and_zero_components", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/mf/portfolios/Example%20Direct%20Fund/holdings", url.Values{
				"month":     {"2025-03"},
				"page":      {"1"},
				"page_size": {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"scheme_name": "Example Direct Fund",
				"data": [],
				"pagination": {"page": 1, "page_size": 50, "total_items": 0, "total_pages": 0},
				"expense_ratio": {
					"month": "2025-03",
					"as_of": "2025-03-31",
					"basis": "base_ter",
					"regular": null,
					"direct": {
						"base_expense_ratio": 0.35,
						"brokerage_cost": null,
						"transaction_cost": 0.0,
						"statutory_levies": null,
						"total_expense_ratio": 0.35
					}
				}
			}`)
		})

		got, err := c.MutualFunds.PortfolioHoldings("Example Direct Fund").Month("2025-03").Do(t.Context())
		if err != nil {
			t.Fatalf("PortfolioHoldings().Do() unexpected error: %v", err)
		}
		if got.ExpenseRatio == nil {
			t.Fatal("ExpenseRatio = nil, want non-nil")
		}
		assertEqual(t, "ExpenseRatio.Month", got.ExpenseRatio.Month, "2025-03")
		assertEqual(t, "ExpenseRatio.AsOf", got.ExpenseRatio.AsOf, "2025-03-31")
		assertEqual(t, "ExpenseRatio.Basis", got.ExpenseRatio.Basis, "base_ter")
		assertNilPtr(t, "ExpenseRatio.Regular", got.ExpenseRatio.Regular)
		if got.ExpenseRatio.Direct == nil {
			t.Fatal("ExpenseRatio.Direct = nil, want non-nil")
		}
		assertPtrEqual(t, "ExpenseRatio.Direct.BaseExpenseRatio", got.ExpenseRatio.Direct.BaseExpenseRatio, 0.35)
		assertNilPtr(t, "ExpenseRatio.Direct.BrokerageCost", got.ExpenseRatio.Direct.BrokerageCost)
		assertPtrEqual(t, "ExpenseRatio.Direct.TransactionCost", got.ExpenseRatio.Direct.TransactionCost, 0.0)
		assertNilPtr(t, "ExpenseRatio.Direct.StatutoryLevies", got.ExpenseRatio.Direct.StatutoryLevies)
		assertPtrEqual(t, "ExpenseRatio.Direct.TotalExpenseRatio", got.ExpenseRatio.Direct.TotalExpenseRatio, 0.35)
	})
}

func TestMutualFundsService_PortfolioHoldings_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.MutualFundsService

	for _, tc := range []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFPortfolioHoldings{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.PortfolioHoldings("Axis Flexi Cap Fund").Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Do(nil)
			return err
		}},
		{name: "empty_scheme_name", call: func() error { _, err := c.MutualFunds.PortfolioHoldings("").Do(t.Context()); return err }},
		{name: "dot_scheme_name", call: func() error { _, err := c.MutualFunds.PortfolioHoldings(".").Do(t.Context()); return err }},
		{name: "double_dot_scheme_name", call: func() error { _, err := c.MutualFunds.PortfolioHoldings("..").Do(t.Context()); return err }},
		{name: "page_zero", call: func() error {
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Page(0).Do(t.Context())
			return err
		}},
		{name: "page_size_zero", call: func() error {
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").PageSize(0).Do(t.Context())
			return err
		}},
		{name: "page_size_above_max", call: func() error {
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").PageSize(101).Do(t.Context())
			return err
		}},
		{name: "empty_month", call: func() error {
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Month("").Do(t.Context())
			return err
		}},
		{name: "invalid_month_full_date", call: func() error {
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Month("2026-08-01").Do(t.Context())
			return err
		}},
		{name: "invalid_month_13", call: func() error {
			_, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Month("2026-13").Do(t.Context())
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
}

func TestMutualFundsService_PortfolioHoldings_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_page_size_to_100", func(t *testing.T) {
		t.Parallel()

		var pages []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			assertRequest(t, r, "/v1/mf/portfolios/Axis%20Flexi%20Cap%20Fund/holdings", url.Values{
				"month":     {"2026-08"},
				"page":      {page},
				"page_size": {"100"},
			}, true)

			if page == "2" {
				writeJSON(t, w, http.StatusOK, `{"scheme_name":"Axis Flexi Cap Fund","data":[{"company_name":"H1"}],"pagination":{"page":2,"page_size":100,"total_items":2,"total_pages":3}}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"scheme_name":"Axis Flexi Cap Fund","data":[{"company_name":"H2"}],"pagination":{"page":3,"page_size":100,"total_items":2,"total_pages":3}}`)
		})

		var names []string
		for h, err := range c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Month("2026-08").Page(2).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("PortfolioHoldings().Iter() unexpected error: %v", err)
			}
			names = append(names, h.CompanyName)
		}
		if !slices.Equal(names, []string{"H1", "H2"}) {
			t.Errorf("Iter() company names = %v, want [H1 H2]", names)
		}
		if !slices.Equal(pages, []string{"2", "3"}) {
			t.Errorf("Iter() pages = %v, want [2 3]", pages)
		}
	})

	t.Run("all_overrides_page_and_page_size", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/mf/portfolios/Axis%20Flexi%20Cap%20Fund/holdings", url.Values{
					"page":      {"1"},
					"page_size": {"100"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"scheme_name":"Axis Flexi Cap Fund","data":[{"company_name":"H1"}],"pagination":{"page":1,"page_size":100,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/mf/portfolios/Axis%20Flexi%20Cap%20Fund/holdings", url.Values{
					"page":      {"2"},
					"page_size": {"100"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"scheme_name":"Axis Flexi Cap Fund","data":[{"company_name":"H2"}],"pagination":{"page":2,"page_size":100,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").Page(5).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("PortfolioHoldings().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].CompanyName", items[0].CompanyName, "H1")
		assertEqual(t, "items[1].CompanyName", items[1].CompanyName, "H2")
	})

	t.Run("all_discards_partial_results_on_error", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				writeJSON(t, w, http.StatusOK, `{"scheme_name":"Axis Flexi Cap Fund","data":[{"company_name":"H1"}],"pagination":{"page":1,"page_size":100,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusTooManyRequests, `{"detail":"quota exceeded"}`)
		})

		items, err := c.MutualFunds.PortfolioHoldings("Axis Flexi Cap Fund").All(t.Context())
		if !errors.Is(err, bharatstock.ErrTooManyRequests) {
			t.Fatalf("PortfolioHoldings().All() err = %v, want ErrTooManyRequests", err)
		}
		if items != nil {
			t.Errorf("PortfolioHoldings().All() items = %v, want nil on error", items)
		}
	})
}

func TestMutualFundsService_Coverage(t *testing.T) {
	t.Parallel()

	t.Run("public_endpoint_omits_api_key_and_decodes", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// Public endpoint must omit X-API-Key.
			assertRequest(t, r, "/v1/mf-coverage", nil, false)
			writeJSON(t, w, http.StatusOK, `{
				"house_count": 44,
				"first_party_count": 42,
				"scheme_count": 1480,
				"latest_month": "2026-11",
				"houses": [
					{
						"fund_house": "HDFC Mutual Fund",
						"latest_month": "2026-11",
						"scheme_count": 65,
						"first_party": true
					},
					{
						"fund_house": "Legacy AMC",
						"latest_month": null,
						"scheme_count": 3,
						"first_party": false
					}
				]
			}`)
		})

		got, err := c.MutualFunds.Coverage().Do(t.Context())
		if err != nil {
			t.Fatalf("MutualFunds.Coverage().Do() unexpected error: %v", err)
		}
		assertEqual(t, "HouseCount", got.HouseCount, 44)
		assertEqual(t, "FirstPartyCount", got.FirstPartyCount, 42)
		assertEqual(t, "SchemeCount", got.SchemeCount, 1480)
		assertPtrEqual(t, "LatestMonth", got.LatestMonth, "2026-11")
		assertEqual(t, "len(Houses)", len(got.Houses), 2)

		assertEqual(t, "Houses[0].FundHouse", got.Houses[0].FundHouse, "HDFC Mutual Fund")
		assertPtrEqual(t, "Houses[0].LatestMonth", got.Houses[0].LatestMonth, "2026-11")
		assertEqual(t, "Houses[0].SchemeCount", got.Houses[0].SchemeCount, 65)
		assertEqual(t, "Houses[0].FirstParty", got.Houses[0].FirstParty, true)

		assertEqual(t, "Houses[1].FundHouse", got.Houses[1].FundHouse, "Legacy AMC")
		assertNilPtr(t, "Houses[1].LatestMonth", got.Houses[1].LatestMonth)
		assertEqual(t, "Houses[1].SchemeCount", got.Houses[1].SchemeCount, 3)
		assertEqual(t, "Houses[1].FirstParty", got.Houses[1].FirstParty, false)
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusServiceUnavailable, `{"detail":"cache unavailable"}`)
		})

		_, err := c.MutualFunds.Coverage().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("Coverage().Do() err = %v, want ErrServer", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.MutualFundsService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMFCoverage{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Coverage().Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.MutualFunds.Coverage().Do(nil)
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
