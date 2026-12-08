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

func TestDealsService_Block_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/deals/block", url.Values{
				"page":      {"1"},
				"page_size": {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"symbol": "RELIANCE",
						"company_name": "Reliance Industries Ltd",
						"deal_date": "2026-12-04",
						"client_name": "ALPHA FUND",
						"buy_sell": "BUY",
						"quantity": 150000,
						"avg_price": 2950.75,
						"remarks": "Block window 1"
					},
					{
						"symbol": null,
						"company_name": null,
						"deal_date": "2026-12-03",
						"client_name": "BETA FUND",
						"buy_sell": "SELL",
						"quantity": null,
						"avg_price": null,
						"remarks": null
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

		got, err := c.Deals.Block().Do(t.Context())
		if err != nil {
			t.Fatalf("Deals.Block().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertEqual(t, "Pagination", got.Pagination, bharatstock.Pagination{
			Page: 1, PageSize: 50, TotalItems: 2, TotalPages: 1,
		})

		first := got.Data[0]
		assertPtrEqual(t, "Data[0].Symbol", first.Symbol, "RELIANCE")
		assertPtrEqual(t, "Data[0].CompanyName", first.CompanyName, "Reliance Industries Ltd")
		assertEqual(t, "Data[0].DealDate", first.DealDate, "2026-12-04")
		assertEqual(t, "Data[0].ClientName", first.ClientName, "ALPHA FUND")
		assertEqual(t, "Data[0].BuySell", first.BuySell, "BUY")
		assertPtrEqual(t, "Data[0].Quantity", first.Quantity, int64(150000))
		assertPtrEqual(t, "Data[0].AvgPrice", first.AvgPrice, 2950.75)
		assertPtrEqual(t, "Data[0].Remarks", first.Remarks, "Block window 1")

		second := got.Data[1]
		assertNilPtr(t, "Data[1].Symbol", second.Symbol)
		assertNilPtr(t, "Data[1].CompanyName", second.CompanyName)
		assertEqual(t, "Data[1].DealDate", second.DealDate, "2026-12-03")
		assertEqual(t, "Data[1].BuySell", second.BuySell, "SELL")
		assertNilPtr(t, "Data[1].Quantity", second.Quantity)
		assertNilPtr(t, "Data[1].AvgPrice", second.AvgPrice)
		assertNilPtr(t, "Data[1].Remarks", second.Remarks)
	})

	t.Run("filters_canonicalization_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/deals/block", url.Values{
					"buy_sell":  {"SELL"},
					"page":      {"3"},
					"page_size": {"200"},
				}, true)
			} else {
				// Base builder must remain unmodified after chaining.
				assertRequest(t, r, "/v1/deals/block", url.Values{
					"page":      {"1"},
					"page_size": {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.Deals.Block()
		derived := base.BuySell("  sell ").Page(3).PageSize(200)

		if _, err := derived.Do(t.Context()); err != nil {
			t.Fatalf("derived.Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base.Do() unexpected error: %v", err)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(2))
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusUnauthorized, `{"detail":"invalid api key"}`)
		})

		_, err := c.Deals.Block().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrUnauthorized) {
			t.Fatalf("Deals.Block().Do() err = %v, want ErrUnauthorized", err)
		}
	})
}

func TestDealsService_Block_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.DealsService

	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "zero_value_request",
			call: func() error {
				_, err := (bharatstock.RequestDealsBlock{}).Do(t.Context())
				return err
			},
		},
		{
			name: "nil_service",
			call: func() error {
				_, err := nilSvc.Block().Do(t.Context())
				return err
			},
		},
		{
			name: "nil_context",
			call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Deals.Block().Do(nil)
				return err
			},
		},
		{
			name: "page_zero",
			call: func() error {
				_, err := c.Deals.Block().Page(0).Do(t.Context())
				return err
			},
		},
		{
			name: "page_size_below_min",
			call: func() error {
				_, err := c.Deals.Block().PageSize(0).Do(t.Context())
				return err
			},
		},
		{
			name: "page_size_above_max",
			call: func() error {
				_, err := c.Deals.Block().PageSize(201).Do(t.Context())
				return err
			},
		},
		{
			name: "invalid_buy_sell",
			call: func() error {
				_, err := c.Deals.Block().BuySell("HOLD").Do(t.Context())
				return err
			},
		},
		{
			name: "empty_buy_sell",
			call: func() error {
				_, err := c.Deals.Block().BuySell("   ").Do(t.Context())
				return err
			},
		},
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

func TestDealsService_Block_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_unset_page_size_and_walks_from_configured_page", func(t *testing.T) {
		t.Parallel()

		var pages []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			assertRequest(t, r, "/v1/deals/block", url.Values{
				"buy_sell":  {"BUY"},
				"page":      {page},
				"page_size": {"200"},
			}, true)

			if page == "2" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"C1","buy_sell":"BUY"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":3}}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-03","client_name":"C2","buy_sell":"BUY"}],"pagination":{"page":3,"page_size":200,"total_items":2,"total_pages":3}}`)
		})

		var names []string
		for item, err := range c.Deals.Block().BuySell("buy").Page(2).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Iter() unexpected error: %v", err)
			}
			names = append(names, item.ClientName)
		}
		if !slices.Equal(names, []string{"C1", "C2"}) {
			t.Errorf("Iter() client names = %v, want [C1 C2]", names)
		}
		if !slices.Equal(pages, []string{"2", "3"}) {
			t.Errorf("Iter() fetched pages = %v, want [2 3]", pages)
		}
	})

	t.Run("iter_respects_explicit_page_size_and_early_break", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			assertRequest(t, r, "/v1/deals/block", url.Values{
				"page":      {"1"},
				"page_size": {"10"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"C1","buy_sell":"BUY"},{"deal_date":"2026-12-03","client_name":"C2","buy_sell":"SELL"}],"pagination":{"page":1,"page_size":10,"total_items":20,"total_pages":2}}`)
		})

		var got []string
		for item, err := range c.Deals.Block().PageSize(10).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Iter() unexpected error: %v", err)
			}
			got = append(got, item.ClientName)
			break
		}
		if !slices.Equal(got, []string{"C1"}) {
			t.Errorf("Iter() early break = %v, want [C1]", got)
		}
		assertEqual(t, "HTTP calls", calls.Load(), int32(1))
	})

	t.Run("all_overrides_page_and_page_size", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/deals/block", url.Values{
					"buy_sell":  {"SELL"},
					"page":      {"1"},
					"page_size": {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"S1","buy_sell":"SELL"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/deals/block", url.Values{
					"buy_sell":  {"SELL"},
					"page":      {"2"},
					"page_size": {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-03","client_name":"S2","buy_sell":"SELL"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Deals.Block().BuySell("SELL").Page(5).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].ClientName", items[0].ClientName, "S1")
		assertEqual(t, "items[1].ClientName", items[1].ClientName, "S2")
	})

	t.Run("all_discards_partial_results_on_error", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"S1","buy_sell":"SELL"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusInternalServerError, `{"detail":"db timeout"}`)
		})

		items, err := c.Deals.Block().All(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("All() err = %v, want ErrServer", err)
		}
		if items != nil {
			t.Errorf("All() items = %v, want nil on error", items)
		}
	})
}

func TestDealsService_Bulk_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/deals/bulk", url.Values{
				"page":      {"1"},
				"page_size": {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"symbol": "TCS",
						"company_name": "Tata Consultancy Services Ltd",
						"deal_date": "2026-12-05",
						"client_name": "OMEGA CAPITAL",
						"buy_sell": "BUY",
						"quantity": 500000,
						"avg_price": 4120.5,
						"remarks": "Bulk"
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 1, "total_pages": 1}
			}`)
		})

		got, err := c.Deals.Bulk().Do(t.Context())
		if err != nil {
			t.Fatalf("Deals.Bulk().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		assertPtrEqual(t, "Data[0].Symbol", got.Data[0].Symbol, "TCS")
		assertPtrEqual(t, "Data[0].Quantity", got.Data[0].Quantity, int64(500000))
		assertPtrEqual(t, "Data[0].AvgPrice", got.Data[0].AvgPrice, 4120.5)
	})

	t.Run("explicit_params_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/deals/bulk", url.Values{
					"buy_sell":  {"BUY"},
					"page":      {"2"},
					"page_size": {"1"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/deals/bulk", url.Values{
					"page":      {"1"},
					"page_size": {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.Deals.Bulk()
		if _, err := base.BuySell("buy").Page(2).PageSize(1).Do(t.Context()); err != nil {
			t.Fatalf("derived Bulk().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Bulk().Do() unexpected error: %v", err)
		}
	})
}

func TestDealsService_Bulk_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.DealsService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestDealsBulk{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.Bulk().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Deals.Bulk().Do(nil)
			return err
		}},
		{name: "page_negative", call: func() error { _, err := c.Deals.Bulk().Page(-1).Do(t.Context()); return err }},
		{name: "page_size_zero", call: func() error { _, err := c.Deals.Bulk().PageSize(0).Do(t.Context()); return err }},
		{name: "page_size_above_max", call: func() error { _, err := c.Deals.Bulk().PageSize(201).Do(t.Context()); return err }},
		{name: "invalid_buy_sell", call: func() error { _, err := c.Deals.Bulk().BuySell("SHORT").Do(t.Context()); return err }},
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

func TestDealsService_Bulk_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_validation_error_without_http", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var gotErr error
		for _, err := range c.Deals.Bulk().BuySell("BAD").Iter(t.Context()) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, bharatstock.ErrInvalidArgument) {
			t.Errorf("Bulk().Iter() err = %v, want ErrInvalidArgument", gotErr)
		}
	})

	t.Run("all_fetches_all_pages_at_max_page_size", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/deals/bulk", url.Values{
					"page":      {"1"},
					"page_size": {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-05","client_name":"B1","buy_sell":"BUY"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/deals/bulk", url.Values{
					"page":      {"2"},
					"page_size": {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"B2","buy_sell":"SELL"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Deals.Bulk().Page(9).PageSize(5).All(t.Context())
		if err != nil {
			t.Fatalf("Bulk().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].ClientName", items[0].ClientName, "B1")
		assertEqual(t, "items[1].ClientName", items[1].ClientName, "B2")
	})

	t.Run("iter_respects_explicit_page_size", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/deals/bulk", url.Values{
				"page":      {"2"},
				"page_size": {"25"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"B2","buy_sell":"SELL"}],"pagination":{"page":2,"page_size":25,"total_items":26,"total_pages":2}}`)
		})

		var names []string
		for item, err := range c.Deals.Bulk().Page(2).PageSize(25).Iter(t.Context()) {
			if err != nil {
				t.Fatalf("Bulk().Iter() unexpected error: %v", err)
			}
			names = append(names, item.ClientName)
		}
		if !slices.Equal(names, []string{"B2"}) {
			t.Errorf("Bulk().Iter() names = %v, want [B2]", names)
		}
	})
}

func TestDealsService_InsiderTrades_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/insider-trades", url.Values{
				"promoters_only": {"false"},
				"page":           {"1"},
				"page_size":      {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"symbol": "INFY",
						"company_name": "Infosys Ltd",
						"acquirer_name": "N. R. Narayana Murthy",
						"person_category": "Promoter",
						"is_promoter": true,
						"transaction_type": "acquisition",
						"quantity": 10000,
						"value": 18500000.5,
						"shares_before_pct": 0.40,
						"shares_after_pct": 0.41,
						"mode": "Market Purchase",
						"regulation": "7(2)",
						"intimation_date": "2026-12-05",
						"acquisition_from_date": "2026-12-03",
						"acquisition_to_date": "2026-12-04",
						"remarks": "Disclosed under PIT"
					},
					{
						"symbol": null,
						"company_name": null,
						"acquirer_name": "Jane Doe",
						"person_category": null,
						"is_promoter": false,
						"transaction_type": "disposal",
						"quantity": null,
						"value": null,
						"shares_before_pct": null,
						"shares_after_pct": null,
						"mode": null,
						"regulation": null,
						"intimation_date": null,
						"acquisition_from_date": null,
						"acquisition_to_date": null,
						"remarks": null
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 2, "total_pages": 1}
			}`)
		})

		got, err := c.Deals.InsiderTrades().Do(t.Context())
		if err != nil {
			t.Fatalf("Deals.InsiderTrades().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)

		first := got.Data[0]
		assertPtrEqual(t, "Data[0].Symbol", first.Symbol, "INFY")
		assertPtrEqual(t, "Data[0].CompanyName", first.CompanyName, "Infosys Ltd")
		assertEqual(t, "Data[0].AcquirerName", first.AcquirerName, "N. R. Narayana Murthy")
		assertPtrEqual(t, "Data[0].PersonCategory", first.PersonCategory, "Promoter")
		assertEqual(t, "Data[0].IsPromoter", first.IsPromoter, true)
		assertEqual(t, "Data[0].TransactionType", first.TransactionType, "acquisition")
		assertPtrEqual(t, "Data[0].Quantity", first.Quantity, int64(10000))
		assertPtrEqual(t, "Data[0].Value", first.Value, 18500000.5)
		assertPtrEqual(t, "Data[0].SharesBeforePct", first.SharesBeforePct, 0.40)
		assertPtrEqual(t, "Data[0].SharesAfterPct", first.SharesAfterPct, 0.41)
		assertPtrEqual(t, "Data[0].Mode", first.Mode, "Market Purchase")
		assertPtrEqual(t, "Data[0].Regulation", first.Regulation, "7(2)")
		assertPtrEqual(t, "Data[0].IntimationDate", first.IntimationDate, "2026-12-05")
		assertPtrEqual(t, "Data[0].AcquisitionFromDate", first.AcquisitionFromDate, "2026-12-03")
		assertPtrEqual(t, "Data[0].AcquisitionToDate", first.AcquisitionToDate, "2026-12-04")
		assertPtrEqual(t, "Data[0].Remarks", first.Remarks, "Disclosed under PIT")

		second := got.Data[1]
		assertNilPtr(t, "Data[1].Symbol", second.Symbol)
		assertEqual(t, "Data[1].AcquirerName", second.AcquirerName, "Jane Doe")
		assertEqual(t, "Data[1].IsPromoter", second.IsPromoter, false)
		assertEqual(t, "Data[1].TransactionType", second.TransactionType, "disposal")
		assertNilPtr(t, "Data[1].Quantity", second.Quantity)
		assertNilPtr(t, "Data[1].IntimationDate", second.IntimationDate)
	})

	t.Run("filters_canonicalization_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/insider-trades", url.Values{
					"transaction_type": {"acquisition"},
					"promoters_only":   {"true"},
					"page":             {"2"},
					"page_size":        {"100"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/insider-trades", url.Values{
					"promoters_only": {"false"},
					"page":           {"1"},
					"page_size":      {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.Deals.InsiderTrades()
		derived := base.TransactionType("  ACQUISITION ").PromotersOnly(true).Page(2).PageSize(100)

		if _, err := derived.Do(t.Context()); err != nil {
			t.Fatalf("derived InsiderTrades().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base InsiderTrades().Do() unexpected error: %v", err)
		}
	})
}

func TestDealsService_InsiderTrades_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.DealsService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestDealsInsiderTrades{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.InsiderTrades().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Deals.InsiderTrades().Do(nil)
			return err
		}},
		{name: "page_zero", call: func() error { _, err := c.Deals.InsiderTrades().Page(0).Do(t.Context()); return err }},
		{name: "page_size_zero", call: func() error { _, err := c.Deals.InsiderTrades().PageSize(0).Do(t.Context()); return err }},
		{name: "page_size_above_max", call: func() error { _, err := c.Deals.InsiderTrades().PageSize(201).Do(t.Context()); return err }},
		{name: "invalid_transaction_type", call: func() error { _, err := c.Deals.InsiderTrades().TransactionType("pledge").Do(t.Context()); return err }},
		{name: "empty_transaction_type", call: func() error { _, err := c.Deals.InsiderTrades().TransactionType("").Do(t.Context()); return err }},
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

func TestDealsService_InsiderTrades_IterAndAll(t *testing.T) {
	t.Parallel()

	t.Run("iter_upgrades_page_size_and_propagates_filters", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/insider-trades", url.Values{
					"transaction_type": {"disposal"},
					"promoters_only":   {"true"},
					"page":             {"1"},
					"page_size":        {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"acquirer_name":"P1","is_promoter":true,"transaction_type":"disposal"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/insider-trades", url.Values{
					"transaction_type": {"disposal"},
					"promoters_only":   {"true"},
					"page":             {"2"},
					"page_size":        {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"acquirer_name":"P2","is_promoter":true,"transaction_type":"disposal"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Deals.InsiderTrades().TransactionType("DISPOSAL").PromotersOnly(true).Page(4).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("InsiderTrades().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].AcquirerName", items[0].AcquirerName, "P1")
		assertEqual(t, "items[1].AcquirerName", items[1].AcquirerName, "P2")
	})

	t.Run("iter_mid_stream_error", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				writeJSON(t, w, http.StatusOK, `{"data":[{"acquirer_name":"P1","is_promoter":false,"transaction_type":"acquisition"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusTooManyRequests, `{"detail":"quota exceeded"}`)
		})

		var names []string
		var gotErr error
		for item, err := range c.Deals.InsiderTrades().Iter(t.Context()) {
			if err != nil {
				gotErr = err
				break
			}
			names = append(names, item.AcquirerName)
		}
		if !slices.Equal(names, []string{"P1"}) {
			t.Errorf("Iter() items before error = %v, want [P1]", names)
		}
		if !errors.Is(gotErr, bharatstock.ErrTooManyRequests) {
			t.Errorf("Iter() err = %v, want ErrTooManyRequests", gotErr)
		}
	})
}
