package bharatstock_test

import (
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/avr-main/bharatstock-go"
)

func TestClient_Search(t *testing.T) {
	t.Parallel()

	t.Run("defaults_trim_and_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/search", url.Values{
				"q":     {"reliance"},
				"limit": {"10"},
			}, true)
			writeJSON(t, w, http.StatusOK, `[
				{"symbol":"RELIANCE","isin":"INE002A01018","company_name":"Reliance Industries Ltd","exchange":"NSE","is_active":true},
				{"symbol":"RELINFRA","isin":"INE036A01016","company_name":"Reliance Infrastructure Ltd","exchange":"NSE","is_active":true}
			]`)
		})

		got, err := c.Search("  reliance  ").Do(t.Context())
		if err != nil {
			t.Fatalf("Search().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(got)", len(got), 2)
	})

	t.Run("explicit_limit_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/search", url.Values{
					"q":     {"TCS"},
					"limit": {"50"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/search", url.Values{
					"q":     {"TCS"},
					"limit": {"10"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `[]`)
		})

		base := c.Search("TCS")
		if _, err := base.Limit(50).Do(t.Context()); err != nil {
			t.Fatalf("derived Search().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Search().Do() unexpected error: %v", err)
		}
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusUnauthorized, `{"detail":"invalid api key"}`)
		})

		_, err := c.Search("TCS").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrUnauthorized) {
			t.Fatalf("Search().Do() err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilClient *bharatstock.Client

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestSearch{}).Do(t.Context()); return err }},
			{name: "nil_client", call: func() error { _, err := nilClient.Search("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Search("TCS").Do(nil)
				return err
			}},
			{name: "empty_query", call: func() error { _, err := c.Search("").Do(t.Context()); return err }},
			{name: "whitespace_query", call: func() error { _, err := c.Search(" \t ").Do(t.Context()); return err }},
			{name: "limit_zero", call: func() error { _, err := c.Search("TCS").Limit(0).Do(t.Context()); return err }},
			{name: "limit_above_max", call: func() error { _, err := c.Search("TCS").Limit(51).Do(t.Context()); return err }},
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

func TestClient_Screener_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/screener", url.Values{
				"page":       {"1"},
				"page_size":  {"50"},
				"sort_by":    {"market_cap"},
				"sort_order": {"desc"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"symbol": "TCS",
						"company_name": "Tata Consultancy Services Ltd",
						"sector": "Information Technology",
						"exchange": "NSE",
						"price": 4100.5,
						"high_52w": 4592.25,
						"low_52w": 3591.5,
						"distance_from_52w_high_pct": -10.71,
						"distance_from_52w_low_pct": 14.17,
						"avg_volume_30d": 2150000,
						"avg_delivery_pct_30d": 62.4,
						"avg_turnover_30d": 88000.5,
						"price_vs_200dma_pct": 3.5,
						"price_vs_50dma_pct": 1.2,
						"return_1w": 1.1,
						"return_1m": 3.4,
						"return_3m": 5.2,
						"return_6m": 8.9,
						"return_1y": 14.5,
						"return_2y": 22.1,
						"return_3y": 31.0,
						"return_5y": 65.4,
						"volatility_30d": 18.2,
						"volatility_365d": 21.5,
						"market_cap": 1485000.0,
						"pe_ratio": 29.4,
						"pb_ratio": 15.2,
						"book_value_per_share": 269.7,
						"roe": 51.4,
						"roce": 64.2,
						"dividend_yield": 1.45,
						"earnings_yield": 3.4,
						"peg_ratio": 2.1,
						"ev_to_ebitda": 21.3,
						"enterprise_value": 14500000000000,
						"price_to_sales": 6.1,
						"eps": 139.4,
						"diluted_eps": 139.1,
						"cash_per_share": 95.0,
						"revenue_per_share": 670.0,
						"operating_margin": 24.6,
						"net_margin": 19.2,
						"ebitda_margin": 26.8,
						"ebitda": 650000000000,
						"revenue_ttm": 2450000000000,
						"net_profit_ttm": 470000000000,
						"revenue_growth_yoy": 8.5,
						"profit_growth_yoy": 11.2,
						"eps_growth_yoy": 11.5,
						"revenue_growth_qoq": 2.1,
						"net_profit_margin_qoq_change": 0.4,
						"debt_to_equity": 0.08,
						"current_ratio": 2.5,
						"interest_coverage": 85.0,
						"total_debt": 80000000000,
						"working_capital": 620000000000,
						"asset_turnover": 1.65,
						"inventory_turnover": null,
						"receivables_days": 68.5,
						"payables_days": 42.0,
						"cash_flow_operating": 445000000000,
						"free_cash_flow": 410000000000,
						"cfo_to_net_profit": 0.95,
						"tax_rate": 25.4,
						"depreciation_to_revenue": 2.1,
						"promoter_holding": 71.77,
						"promoter_holding_change_qoq": 0.0,
						"fii_holding": 12.68,
						"dii_holding": 10.85,
						"mutual_funds_holding": 4.2,
						"public_holding": 4.7,
						"individuals_holding": 3.8,
						"fii_holding_change_qoq": -0.12,
						"dii_holding_change_qoq": 0.15,
						"mutual_funds_holding_change_qoq": 0.08,
						"total_shares": 3618087518,
						"computed_at": "2026-12-08",
						"last_trade_date": "2026-12-07",
						"price_stale": false
					},
					{
						"symbol": "STALECO",
						"company_name": "Stale Co Ltd",
						"sector": null,
						"exchange": "BSE",
						"pe_ratio": null,
						"earnings_yield": null,
						"peg_ratio": null,
						"price_stale": true
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 2, "total_pages": 1}
			}`)
		})

		got, err := c.Screener().Do(t.Context())
		if err != nil {
			t.Fatalf("Screener().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertEqual(t, "Pagination", got.Pagination, bharatstock.Pagination{
			Page: 1, PageSize: 50, TotalItems: 2, TotalPages: 1,
		})

		first := got.Data[0]
		assertEqual(t, "Data[0].Symbol", first.Symbol, "TCS")
		assertEqual(t, "Data[0].CompanyName", first.CompanyName, "Tata Consultancy Services Ltd")
		assertPtrEqual(t, "Data[0].Sector", first.Sector, "Information Technology")
		assertEqual(t, "Data[0].Exchange", first.Exchange, "NSE")
		assertPtrEqual(t, "Data[0].Price", first.Price, 4100.5)
		assertPtrEqual(t, "Data[0].DistanceFrom52WHighPct", first.DistanceFrom52WHighPct, -10.71)
		assertPtrEqual(t, "Data[0].Return5Y", first.Return5Y, 65.4)
		assertPtrEqual(t, "Data[0].MarketCap", first.MarketCap, 1485000.0)
		assertPtrEqual(t, "Data[0].PERatio", first.PERatio, 29.4)
		assertPtrEqual(t, "Data[0].OperatingMargin", first.OperatingMargin, 24.6)
		assertPtrEqual(t, "Data[0].DebtToEquity", first.DebtToEquity, 0.08)
		assertNilPtr(t, "Data[0].InventoryTurnover", first.InventoryTurnover)
		assertPtrEqual(t, "Data[0].FreeCashFlow", first.FreeCashFlow, 410000000000.0)
		assertPtrEqual(t, "Data[0].PromoterHolding", first.PromoterHolding, 71.77)
		assertPtrEqual(t, "Data[0].TotalShares", first.TotalShares, 3618087518.0)
		assertPtrEqual(t, "Data[0].ComputedAt", first.ComputedAt, "2026-12-08")
		assertPtrEqual(t, "Data[0].LastTradeDate", first.LastTradeDate, "2026-12-07")
		assertPtrEqual(t, "Data[0].PriceStale", first.PriceStale, false)

		second := got.Data[1]
		assertEqual(t, "Data[1].Symbol", second.Symbol, "STALECO")
		assertNilPtr(t, "Data[1].Sector", second.Sector)
		assertNilPtr(t, "Data[1].PERatio", second.PERatio)
		assertNilPtr(t, "Data[1].EarningsYield", second.EarningsYield)
		assertNilPtr(t, "Data[1].PEGRatio", second.PEGRatio)
		assertPtrEqual(t, "Data[1].PriceStale", second.PriceStale, true)
	})

	t.Run("all_filter_helpers_neg_zero_raw_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/screener", url.Values{
					"page":       {"2"},
					"page_size":  {"100"},
					"sector":     {"Information Technology"},
					"exchange":   {"NSE"},
					"sort_by":    {"roe"},
					"sort_order": {"asc"},
					"filter": {
						"pe_ratio.lt.25.5",
						"roe.gt.15",
						"market_cap.gte.5000",
						"debt_to_equity.lte.0",
						"promoter_holding.eq.50",
						"distance_from_52w_high_pct.gt.-10",
						"new_upstream_metric.gt.100",
					},
				}, true)
			case 2:
				assertRequest(t, r, "/v1/screener", url.Values{
					"page":       {"1"},
					"page_size":  {"50"},
					"sort_by":    {"custom_upstream_sort"},
					"sort_order": {"desc"},
					"filter":     {"pe_ratio.lt.25.5", "roce.gt.20"},
				}, true)
			case 3:
				// Shared base builder must retain only its single original filter.
				assertRequest(t, r, "/v1/screener", url.Values{
					"page":       {"1"},
					"page_size":  {"50"},
					"sort_by":    {"market_cap"},
					"sort_order": {"desc"},
					"filter":     {"pe_ratio.lt.25.5"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.Screener().FilterLT("  PE_RATIO ", 25.5)

		branchA := base.
			FilterGT("roe", 15).
			FilterGTE("market_cap", 5000).
			FilterLTE("debt_to_equity", math.Copysign(0, -1)).
			FilterEQ("promoter_holding", 50).
			Filter("distance_from_52w_high_pct", " GT ", -10).
			FilterRaw("  new_upstream_metric.gt.100  ").
			Sector("  Information Technology  ").
			Exchange(" nse ").
			SortBy("  ROE ").
			SortOrder(" ASC ").
			Page(2).
			PageSize(100)

		branchB := base.
			FilterGT("roce", 20).
			SortByRaw("  custom_upstream_sort  ")

		if _, err := branchA.Do(t.Context()); err != nil {
			t.Fatalf("branchA Screener().Do() unexpected error: %v", err)
		}
		if _, err := branchB.Do(t.Context()); err != nil {
			t.Fatalf("branchB Screener().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Screener().Do() unexpected error: %v", err)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(3))
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusUnprocessableEntity, `{"detail":"invalid filter expression"}`)
		})

		_, err := c.Screener().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrUnprocessableContent) {
			t.Fatalf("Screener().Do() err = %v, want ErrUnprocessableContent", err)
		}
	})
}

func TestClient_Screener_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilClient *bharatstock.Client

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestScreener{}).Do(t.Context()); return err }},
		{name: "nil_client", call: func() error { _, err := nilClient.Screener().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Screener().Do(nil)
			return err
		}},
		{name: "page_zero", call: func() error { _, err := c.Screener().Page(0).Do(t.Context()); return err }},
		{name: "page_size_zero", call: func() error { _, err := c.Screener().PageSize(0).Do(t.Context()); return err }},
		{name: "page_size_above_max", call: func() error { _, err := c.Screener().PageSize(201).Do(t.Context()); return err }},
		{name: "empty_sector", call: func() error { _, err := c.Screener().Sector("   ").Do(t.Context()); return err }},
		{name: "invalid_exchange", call: func() error { _, err := c.Screener().Exchange("MCX").Do(t.Context()); return err }},
		{name: "invalid_sort_order", call: func() error { _, err := c.Screener().SortOrder("up").Do(t.Context()); return err }},
		{name: "unknown_sort_by", call: func() error { _, err := c.Screener().SortBy("not_a_metric").Do(t.Context()); return err }},
		{name: "filter_only_sort_by", call: func() error { _, err := c.Screener().SortBy("distance_from_52w_high_pct").Do(t.Context()); return err }},
		{name: "sort_by_after_sort_by_raw_revalidates", call: func() error {
			_, err := c.Screener().SortByRaw("custom_metric").SortBy("not_a_metric").Do(t.Context())
			return err
		}},
		{name: "empty_sort_by_raw", call: func() error { _, err := c.Screener().SortByRaw("  ").Do(t.Context()); return err }},
		{name: "unknown_filter_metric", call: func() error { _, err := c.Screener().FilterGT("unknown_metric", 10).Do(t.Context()); return err }},
		{name: "empty_filter_metric", call: func() error { _, err := c.Screener().FilterGT("", 10).Do(t.Context()); return err }},
		{name: "invalid_filter_op", call: func() error { _, err := c.Screener().Filter("roe", "ne", 10).Do(t.Context()); return err }},
		{name: "nan_filter_value", call: func() error { _, err := c.Screener().FilterGT("roe", math.NaN()).Do(t.Context()); return err }},
		{name: "pos_inf_filter_value", call: func() error { _, err := c.Screener().FilterGT("roe", math.Inf(1)).Do(t.Context()); return err }},
		{name: "neg_inf_filter_value", call: func() error { _, err := c.Screener().FilterGT("roe", math.Inf(-1)).Do(t.Context()); return err }},
		{name: "empty_filter_raw", call: func() error { _, err := c.Screener().FilterRaw("   ").Do(t.Context()); return err }},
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

func TestClient_Screener_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_page_size_to_200_and_walks_from_page", func(t *testing.T) {
		t.Parallel()

		var pages []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			assertRequest(t, r, "/v1/screener", url.Values{
				"page":       {page},
				"page_size":  {"200"},
				"sort_by":    {"roe"},
				"sort_order": {"desc"},
				"filter":     {"roe.gt.15"},
			}, true)

			if page == "2" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"TCS","company_name":"TCS","exchange":"NSE"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":3}}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"INFY","company_name":"Infosys","exchange":"NSE"}],"pagination":{"page":3,"page_size":200,"total_items":2,"total_pages":3}}`)
		})

		var symbols []string
		for row, err := range c.Screener().FilterGT("roe", 15).SortBy("roe").Page(2).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Screener().Iter() unexpected error: %v", err)
			}
			symbols = append(symbols, row.Symbol)
		}
		if !slices.Equal(symbols, []string{"TCS", "INFY"}) {
			t.Errorf("Iter() symbols = %v, want [TCS INFY]", symbols)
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
			assertRequest(t, r, "/v1/screener", url.Values{
				"page":       {"1"},
				"page_size":  {"10"},
				"sort_by":    {"market_cap"},
				"sort_order": {"desc"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"RELIANCE","company_name":"Reliance","exchange":"NSE"},{"symbol":"TCS","company_name":"TCS","exchange":"NSE"}],"pagination":{"page":1,"page_size":10,"total_items":20,"total_pages":2}}`)
		})

		var symbols []string
		for row, err := range c.Screener().PageSize(10).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Screener().Iter() unexpected error: %v", err)
			}
			symbols = append(symbols, row.Symbol)
			break
		}
		if !slices.Equal(symbols, []string{"RELIANCE"}) {
			t.Errorf("Iter() early break = %v, want [RELIANCE]", symbols)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(1))
	})

	t.Run("all_overrides_page_and_page_size", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/screener", url.Values{
					"page":       {"1"},
					"page_size":  {"200"},
					"sort_by":    {"market_cap"},
					"sort_order": {"desc"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"RELIANCE","company_name":"Reliance","exchange":"NSE"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/screener", url.Values{
					"page":       {"2"},
					"page_size":  {"200"},
					"sort_by":    {"market_cap"},
					"sort_order": {"desc"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"TCS","company_name":"TCS","exchange":"NSE"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Screener().Page(9).PageSize(5).All(t.Context())
		if err != nil {
			t.Fatalf("Screener().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].Symbol", items[0].Symbol, "RELIANCE")
		assertEqual(t, "items[1].Symbol", items[1].Symbol, "TCS")
	})

	t.Run("all_discards_partial_results_on_error", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"RELIANCE","company_name":"Reliance","exchange":"NSE"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusInternalServerError, `{"detail":"timeout"}`)
		})

		items, err := c.Screener().All(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("Screener().All() err = %v, want ErrServer", err)
		}
		if items != nil {
			t.Errorf("Screener().All() items = %v, want nil on error", items)
		}
	})
}

func TestClient_Get(t *testing.T) {
	t.Parallel()

	t.Run("authenticated_with_params_add_param_query_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/custom/resource", url.Values{
					"mode":   {"fast"},
					"filter": {"a.gt.1", "b.lt.2"},
					"extra":  {"x", "y"},
				}, true)
			case 2:
				// Base builder must remain unchanged.
				assertRequest(t, r, "/v1/custom/resource", url.Values{
					"mode": {"slow"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"status":"ok"}`)
		})

		callerParams := url.Values{
			"mode":  {"fast"},
			"extra": {"x", "y"},
		}
		base := c.Get("  v1/custom/resource  ").Param("mode", "slow")
		derived := base.
			AddParam("filter", "a.gt.1").
			AddParam("filter", "b.lt.2").
			Query(callerParams).
			Query(nil)

		// Mutating callerParams after Query must not affect derived.
		callerParams.Set("mode", "mutated")
		callerParams["extra"][0] = "mutated"

		var out struct {
			Status string `json:"status"`
		}
		if err := derived.Do(t.Context(), &out); err != nil {
			t.Fatalf("derived Get().Do() unexpected error: %v", err)
		}
		assertEqual(t, "out.Status", out.Status, "ok")

		var outBase map[string]string
		if err := base.Do(t.Context(), &outBase); err != nil {
			t.Fatalf("base Get().Do() unexpected error: %v", err)
		}
		assertEqual(t, "outBase[status]", outBase["status"], "ok")
		assertEqual(t, "HTTP calls", calls.Load(), int32(2))
	})

	t.Run("without_auth_omits_api_key", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/public-ping", nil, false)
			writeJSON(t, w, http.StatusOK, `{"alive":true}`)
		})

		var out struct {
			Alive bool `json:"alive"`
		}
		if err := c.Get("/v1/public-ping").WithoutAuth().Do(t.Context(), &out); err != nil {
			t.Fatalf("Get().WithoutAuth().Do() unexpected error: %v", err)
		}
		assertEqual(t, "out.Alive", out.Alive, true)
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusNotFound, `{"detail":"not found"}`)
		})

		var out map[string]any
		err := c.Get("/v1/missing").Do(t.Context(), &out)
		if !errors.Is(err, bharatstock.ErrNotFound) {
			t.Fatalf("Get().Do() err = %v, want ErrNotFound", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var (
			nilClient *bharatstock.Client
			typedNil  *map[string]any
			out       map[string]any
		)

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { return (bharatstock.RequestGet{}).Do(t.Context(), &out) }},
			{name: "nil_client", call: func() error { return nilClient.Get("/v1/x").Do(t.Context(), &out) }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				return c.Get("/v1/x").Do(nil, &out)
			}},
			{name: "nil_output", call: func() error { return c.Get("/v1/x").Do(t.Context(), nil) }},
			{name: "typed_nil_output", call: func() error { return c.Get("/v1/x").Do(t.Context(), typedNil) }},
			{name: "non_pointer_output", call: func() error { return c.Get("/v1/x").Do(t.Context(), out) }},
			{name: "empty_path", call: func() error { return c.Get("").Do(t.Context(), &out) }},
			{name: "whitespace_path", call: func() error { return c.Get("   ").Do(t.Context(), &out) }},
			{name: "control_char_in_path", call: func() error { return c.Get("/v1/x\ny").Do(t.Context(), &out) }},
			{name: "del_char_in_path", call: func() error { return c.Get("/v1/x\x7f").Do(t.Context(), &out) }},
			{name: "full_url_with_scheme", call: func() error { return c.Get("https://evil.example.com/v1/x").Do(t.Context(), &out) }},
			{name: "scheme_relative_url", call: func() error { return c.Get("//evil.example.com/v1/x").Do(t.Context(), &out) }},
			{name: "path_with_query_string", call: func() error { return c.Get("/v1/x?a=1").Do(t.Context(), &out) }},
			{name: "path_with_fragment", call: func() error { return c.Get("/v1/x#top").Do(t.Context(), &out) }},
			{name: "empty_param_key", call: func() error { return c.Get("/v1/x").Param("", "1").Do(t.Context(), &out) }},
			{name: "whitespace_add_param_key", call: func() error { return c.Get("/v1/x").AddParam("  ", "1").Do(t.Context(), &out) }},
			{name: "empty_query_map_key", call: func() error { return c.Get("/v1/x").Query(url.Values{" ": {"1"}}).Do(t.Context(), &out) }},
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
