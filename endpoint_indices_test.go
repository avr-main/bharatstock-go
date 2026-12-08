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

func TestIndicesService_List_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/indices", url.Values{
				"active_only": {"true"},
				"page":        {"1"},
				"page_size":   {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"name": "NIFTY 50",
						"category": "BROAD MARKET INDICES",
						"is_active": true
					},
					{
						"name": "NIFTY LEGACY",
						"category": null,
						"is_active": false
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

		got, err := c.Indices.List().Do(t.Context())
		if err != nil {
			t.Fatalf("Indices.List().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertEqual(t, "Pagination", got.Pagination, bharatstock.Pagination{
			Page: 1, PageSize: 50, TotalItems: 2, TotalPages: 1,
		})

		assertEqual(t, "Data[0].Name", got.Data[0].Name, "NIFTY 50")
		assertPtrEqual(t, "Data[0].Category", got.Data[0].Category, "BROAD MARKET INDICES")
		assertEqual(t, "Data[0].IsActive", got.Data[0].IsActive, true)

		assertEqual(t, "Data[1].Name", got.Data[1].Name, "NIFTY LEGACY")
		assertNilPtr(t, "Data[1].Category", got.Data[1].Category)
		assertEqual(t, "Data[1].IsActive", got.Data[1].IsActive, false)
	})

	t.Run("preserves_category_case_and_builder_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/indices", url.Values{
					"category":    {"Sectoral Indices"},
					"active_only": {"false"},
					"page":        {"2"},
					"page_size":   {"200"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/indices", url.Values{
					"active_only": {"true"},
					"page":        {"1"},
					"page_size":   {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.Indices.List()
		derived := base.Category("  Sectoral Indices  ").ActiveOnly(false).Page(2).PageSize(200)

		if _, err := derived.Do(t.Context()); err != nil {
			t.Fatalf("derived Indices.List().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Indices.List().Do() unexpected error: %v", err)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(2))
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusUnauthorized, `{"detail":"missing key"}`)
		})

		_, err := c.Indices.List().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrUnauthorized) {
			t.Fatalf("Indices.List().Do() err = %v, want ErrUnauthorized", err)
		}
	})
}

func TestIndicesService_List_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.IndicesService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestIndicesList{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.List().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Indices.List().Do(nil)
			return err
		}},
		{name: "empty_category", call: func() error { _, err := c.Indices.List().Category("").Do(t.Context()); return err }},
		{name: "whitespace_category", call: func() error { _, err := c.Indices.List().Category(" \t ").Do(t.Context()); return err }},
		{name: "page_zero", call: func() error { _, err := c.Indices.List().Page(0).Do(t.Context()); return err }},
		{name: "page_size_zero", call: func() error { _, err := c.Indices.List().PageSize(0).Do(t.Context()); return err }},
		{name: "page_size_above_max", call: func() error { _, err := c.Indices.List().PageSize(201).Do(t.Context()); return err }},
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

func TestIndicesService_List_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_page_size_and_walks_from_page", func(t *testing.T) {
		t.Parallel()

		var pages []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			assertRequest(t, r, "/v1/indices", url.Values{
				"category":    {"SECTORAL INDICES"},
				"active_only": {"false"},
				"page":        {page},
				"page_size":   {"200"},
			}, true)

			if page == "2" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"name":"NIFTY IT","is_active":true}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":3}}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"name":"NIFTY BANK","is_active":true}],"pagination":{"page":3,"page_size":200,"total_items":2,"total_pages":3}}`)
		})

		var names []string
		for item, err := range c.Indices.List().Category("SECTORAL INDICES").ActiveOnly(false).Page(2).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Indices.List().Iter() unexpected error: %v", err)
			}
			names = append(names, item.Name)
		}
		if !slices.Equal(names, []string{"NIFTY IT", "NIFTY BANK"}) {
			t.Errorf("Iter() names = %v, want [NIFTY IT NIFTY BANK]", names)
		}
		if !slices.Equal(pages, []string{"2", "3"}) {
			t.Errorf("Iter() pages = %v, want [2 3]", pages)
		}
	})

	t.Run("iter_respects_explicit_page_size_and_early_break", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			assertRequest(t, r, "/v1/indices", url.Values{
				"active_only": {"true"},
				"page":        {"1"},
				"page_size":   {"10"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"data":[{"name":"NIFTY 50","is_active":true},{"name":"NIFTY 100","is_active":true}],"pagination":{"page":1,"page_size":10,"total_items":20,"total_pages":2}}`)
		})

		var got []string
		for item, err := range c.Indices.List().PageSize(10).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Iter() unexpected error: %v", err)
			}
			got = append(got, item.Name)
			break
		}
		if !slices.Equal(got, []string{"NIFTY 50"}) {
			t.Errorf("Iter() early break = %v, want [NIFTY 50]", got)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(1))
	})

	t.Run("all_overrides_page_and_page_size", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/indices", url.Values{
					"active_only": {"true"},
					"page":        {"1"},
					"page_size":   {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"name":"NIFTY 50","is_active":true}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/indices", url.Values{
					"active_only": {"true"},
					"page":        {"2"},
					"page_size":   {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"name":"NIFTY NEXT 50","is_active":true}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Indices.List().Page(5).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("Indices.List().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].Name", items[0].Name, "NIFTY 50")
		assertEqual(t, "items[1].Name", items[1].Name, "NIFTY NEXT 50")
	})

	t.Run("all_discards_partial_results_on_error", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				writeJSON(t, w, http.StatusOK, `{"data":[{"name":"NIFTY 50","is_active":true}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusInternalServerError, `{"detail":"server error"}`)
		})

		items, err := c.Indices.List().All(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("Indices.List().All() err = %v, want ErrServer", err)
		}
		if items != nil {
			t.Errorf("Indices.List().All() items = %v, want nil on error", items)
		}
	})
}

func TestIndicesService_Prices_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_path_escaping_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/indices/NIFTY%2050/prices", url.Values{
				"page":      {"1"},
				"page_size": {"100"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"trade_date": "2026-12-04",
						"open": 24100.5,
						"high": 24250.0,
						"low": 24050.25,
						"close": 24210.75,
						"turnover_crores": 31245.6,
						"volume": 285000000
					},
					{
						"trade_date": "2026-12-03",
						"open": null,
						"high": null,
						"low": null,
						"close": null,
						"turnover_crores": null,
						"volume": null
					}
				],
				"pagination": {
					"page": 1,
					"page_size": 100,
					"total_items": 2,
					"total_pages": 1
				}
			}`)
		})

		got, err := c.Indices.Prices("  NIFTY 50  ").Do(t.Context())
		if err != nil {
			t.Fatalf("Indices.Prices().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertEqual(t, "Pagination", got.Pagination, bharatstock.Pagination{
			Page: 1, PageSize: 100, TotalItems: 2, TotalPages: 1,
		})

		first := got.Data[0]
		assertEqual(t, "Data[0].TradeDate", first.TradeDate, "2026-12-04")
		assertPtrEqual(t, "Data[0].Open", first.Open, 24100.5)
		assertPtrEqual(t, "Data[0].High", first.High, 24250.0)
		assertPtrEqual(t, "Data[0].Low", first.Low, 24050.25)
		assertPtrEqual(t, "Data[0].Close", first.Close, 24210.75)
		assertPtrEqual(t, "Data[0].TurnoverCrores", first.TurnoverCrores, 31245.6)
		assertPtrEqual(t, "Data[0].Volume", first.Volume, int64(285000000))

		second := got.Data[1]
		assertEqual(t, "Data[1].TradeDate", second.TradeDate, "2026-12-03")
		assertNilPtr(t, "Data[1].Open", second.Open)
		assertNilPtr(t, "Data[1].High", second.High)
		assertNilPtr(t, "Data[1].Low", second.Low)
		assertNilPtr(t, "Data[1].Close", second.Close)
		assertNilPtr(t, "Data[1].TurnoverCrores", second.TurnoverCrores)
		assertNilPtr(t, "Data[1].Volume", second.Volume)
	})

	t.Run("date_range_special_name_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/indices/NIFTY%20S&P%2F50/prices", url.Values{
					"from":      {"2026-08-01"},
					"to":        {"2026-08-31"},
					"page":      {"3"},
					"page_size": {"1000"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/indices/NIFTY%20S&P%2F50/prices", url.Values{
					"page":      {"1"},
					"page_size": {"100"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":100,"total_items":0,"total_pages":0}}`)
		})

		base := c.Indices.Prices("NIFTY S&P/50")
		derived := base.From(" 2026-08-01 ").To(" 2026-08-31 ").Page(3).PageSize(1000)

		if _, err := derived.Do(t.Context()); err != nil {
			t.Fatalf("derived Indices.Prices().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Indices.Prices().Do() unexpected error: %v", err)
		}
	})

	t.Run("api_not_found", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusNotFound, `{"detail":"index not found"}`)
		})

		_, err := c.Indices.Prices("UNKNOWN").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrNotFound) {
			t.Fatalf("Indices.Prices().Do() err = %v, want ErrNotFound", err)
		}
	})
}

func TestIndicesService_Prices_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.IndicesService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestIndicesPrices{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.Prices("NIFTY 50").Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Indices.Prices("NIFTY 50").Do(nil)
			return err
		}},
		{name: "empty_name", call: func() error { _, err := c.Indices.Prices("").Do(t.Context()); return err }},
		{name: "whitespace_name", call: func() error { _, err := c.Indices.Prices("   ").Do(t.Context()); return err }},
		{name: "dot_name", call: func() error { _, err := c.Indices.Prices(".").Do(t.Context()); return err }},
		{name: "double_dot_name", call: func() error { _, err := c.Indices.Prices("..").Do(t.Context()); return err }},
		{name: "page_zero", call: func() error { _, err := c.Indices.Prices("NIFTY 50").Page(0).Do(t.Context()); return err }},
		{name: "page_size_zero", call: func() error { _, err := c.Indices.Prices("NIFTY 50").PageSize(0).Do(t.Context()); return err }},
		{name: "page_size_above_max", call: func() error { _, err := c.Indices.Prices("NIFTY 50").PageSize(1001).Do(t.Context()); return err }},
		{name: "invalid_from", call: func() error { _, err := c.Indices.Prices("NIFTY 50").From("2026-08").Do(t.Context()); return err }},
		{name: "empty_from", call: func() error { _, err := c.Indices.Prices("NIFTY 50").From("").Do(t.Context()); return err }},
		{name: "invalid_to", call: func() error { _, err := c.Indices.Prices("NIFTY 50").To("2026-02-30").Do(t.Context()); return err }},
		{name: "from_after_to", call: func() error {
			_, err := c.Indices.Prices("NIFTY 50").From("2026-09-01").To("2026-08-31").Do(t.Context())
			return err
		}},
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

func TestIndicesService_Prices_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_page_size_to_1000", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/indices/NIFTY%2050/prices", url.Values{
					"from":      {"2026-08-01"},
					"to":        {"2026-08-31"},
					"page":      {"2"},
					"page_size": {"1000"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-08-15"}],"pagination":{"page":2,"page_size":1000,"total_items":2,"total_pages":3}}`)
			case 2:
				assertRequest(t, r, "/v1/indices/NIFTY%2050/prices", url.Values{
					"from":      {"2026-08-01"},
					"to":        {"2026-08-31"},
					"page":      {"3"},
					"page_size": {"1000"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-08-14"}],"pagination":{"page":3,"page_size":1000,"total_items":2,"total_pages":3}}`)
			}
		})

		var dates []string
		for pt, err := range c.Indices.Prices("NIFTY 50").From("2026-08-01").To("2026-08-31").Page(2).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Indices.Prices().Iter() unexpected error: %v", err)
			}
			dates = append(dates, pt.TradeDate)
		}
		if !slices.Equal(dates, []string{"2026-08-15", "2026-08-14"}) {
			t.Errorf("Iter() dates = %v, want [2026-08-15 2026-08-14]", dates)
		}
	})

	t.Run("all_overrides_page_and_page_size", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/indices/NIFTY%2050/prices", url.Values{
					"page":      {"1"},
					"page_size": {"1000"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-12-04"}],"pagination":{"page":1,"page_size":1000,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/indices/NIFTY%2050/prices", url.Values{
					"page":      {"2"},
					"page_size": {"1000"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-12-03"}],"pagination":{"page":2,"page_size":1000,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Indices.Prices("NIFTY 50").Page(4).PageSize(50).All(t.Context())
		if err != nil {
			t.Fatalf("Indices.Prices().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].TradeDate", items[0].TradeDate, "2026-12-04")
		assertEqual(t, "items[1].TradeDate", items[1].TradeDate, "2026-12-03")
	})

	t.Run("iter_validation_error_without_http", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var gotErr error
		for _, err := range c.Indices.Prices("..").Iter(t.Context()) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, bharatstock.ErrInvalidArgument) {
			t.Errorf("Indices.Prices().Iter() err = %v, want ErrInvalidArgument", gotErr)
		}
	})
}
