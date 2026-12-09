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

func TestStocksService_Shareholding(t *testing.T) {
	t.Parallel()

	t.Run("defaults_decode_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/shareholding", url.Values{
					"page":      {"2"},
					"page_size": {"100"},
					"exchange":  {"NSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/shareholding", url.Values{
					"page":      {"1"},
					"page_size": {"20"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"as_on_date": "2026-09-30",
						"promoter_pct": 50.31,
						"promoter_pledged_pct": 12.45,
						"promoter_encumbered_pct": 15.8,
						"public_pct": 49.69,
						"employee_trust_pct": 0.0,
						"fii_pct": 21.8,
						"dii_pct": 16.4,
						"mutual_funds_pct": 7.9,
						"individuals_pct": 11.2,
						"total_shares": 6766000000
					},
					{
						"as_on_date": "2026-06-30",
						"promoter_pct": 50.31,
						"promoter_pledged_pct": 0.0,
						"promoter_encumbered_pct": 0.0
					},
					{
						"as_on_date": "2026-03-31",
						"promoter_pct": 50.31,
						"promoter_pledged_pct": null,
						"promoter_encumbered_pct": null
					}
				],
				"pagination": {"page": 1, "page_size": 20, "total_items": 3, "total_pages": 1}
			}`)
		})

		base := c.Stocks.Shareholding("RELIANCE")
		got, err := base.Page(2).PageSize(100).Exchange("nse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived Shareholding().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 3)

		row := got.Data[0]
		assertEqual(t, "AsOnDate", row.AsOnDate, "2026-09-30")
		assertPtrEqual(t, "PromoterPct", row.PromoterPct, 50.31)
		assertPtrEqual(t, "PromoterPledgedPct", row.PromoterPledgedPct, 12.45)
		assertPtrEqual(t, "PromoterEncumberedPct", row.PromoterEncumberedPct, 15.8)
		assertPtrEqual(t, "PublicPct", row.PublicPct, 49.69)
		assertPtrEqual(t, "EmployeeTrustPct", row.EmployeeTrustPct, 0.0)
		assertPtrEqual(t, "FIIPct", row.FIIPct, 21.8)
		assertPtrEqual(t, "DIIPct", row.DIIPct, 16.4)
		assertPtrEqual(t, "MutualFundsPct", row.MutualFundsPct, 7.9)
		assertPtrEqual(t, "IndividualsPct", row.IndividualsPct, 11.2)
		assertPtrEqual(t, "TotalShares", row.TotalShares, 6766000000.0)

		zeroRow := got.Data[1]
		assertPtrEqual(t, "Data[1].PromoterPledgedPct", zeroRow.PromoterPledgedPct, 0.0)
		assertPtrEqual(t, "Data[1].PromoterEncumberedPct", zeroRow.PromoterEncumberedPct, 0.0)

		nullRow := got.Data[2]
		assertNilPtr(t, "Data[2].PromoterPledgedPct", nullRow.PromoterPledgedPct)
		assertNilPtr(t, "Data[2].PromoterEncumberedPct", nullRow.PromoterEncumberedPct)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Shareholding().Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksShareholding{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Shareholding("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Shareholding("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.Shareholding("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.Shareholding("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.Shareholding("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.Shareholding("TCS").PageSize(101).Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.Shareholding("TCS").Exchange("BAD").Do(t.Context()); return err }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})

	t.Run("iter_and_all", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/TCS/shareholding", url.Values{"page": {"1"}, "page_size": {"100"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"as_on_date":"2026-09-30"}],"pagination":{"page":1,"page_size":100,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/shareholding", url.Values{"page": {"2"}, "page_size": {"100"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"as_on_date":"2026-06-30"}],"pagination":{"page":2,"page_size":100,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.Shareholding("TCS").Page(4).PageSize(5).All(t.Context())
		if err != nil {
			t.Fatalf("Shareholding().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].AsOnDate", items[0].AsOnDate, "2026-09-30")
		assertEqual(t, "items[1].AsOnDate", items[1].AsOnDate, "2026-06-30")
	})
}

func TestStocksService_MFHoldings(t *testing.T) {
	t.Parallel()

	t.Run("defaults_month_exchange_and_decode", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/mf-holdings", url.Values{
					"month":     {"2026-07"},
					"page":      {"2"},
					"page_size": {"100"},
					"exchange":  {"BSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/mf-holdings", url.Values{
					"page":      {"1"},
					"page_size": {"20"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"portfolio_date": "2026-07-01",
						"fund_house": "SBI Mutual Fund",
						"scheme_name": "SBI Nifty 50 ETF",
						"quantity": 2500000.0,
						"market_value_cr": 735.5,
						"pct_of_aum": 9.12,
						"quantity_change": -25000
					}
				],
				"pagination": {"page": 1, "page_size": 20, "total_items": 1, "total_pages": 1}
			}`)
		})

		base := c.Stocks.MFHoldings("RELIANCE")
		got, err := base.Month(" 2026-07 ").Page(2).PageSize(100).Exchange("bse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived MFHoldings().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		h := got.Data[0]
		assertEqual(t, "PortfolioDate", h.PortfolioDate, "2026-07-01")
		assertEqual(t, "FundHouse", h.FundHouse, "SBI Mutual Fund")
		assertEqual(t, "SchemeName", h.SchemeName, "SBI Nifty 50 ETF")
		assertPtrEqual(t, "Quantity", h.Quantity, 2500000.0)
		assertPtrEqual(t, "MarketValueCr", h.MarketValueCr, 735.5)
		assertPtrEqual(t, "PctOfAUM", h.PctOfAUM, 9.12)
		assertPtrEqual(t, "QuantityChange", h.QuantityChange, int64(-25000))

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base MFHoldings().Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksMFHoldings{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.MFHoldings("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.MFHoldings("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.MFHoldings("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.MFHoldings("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.MFHoldings("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.MFHoldings("TCS").PageSize(101).Do(t.Context()); return err }},
			{name: "invalid_month", call: func() error { _, err := c.Stocks.MFHoldings("TCS").Month("2026-07-01").Do(t.Context()); return err }},
			{name: "empty_month", call: func() error { _, err := c.Stocks.MFHoldings("TCS").Month("").Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.MFHoldings("TCS").Exchange("BAD").Do(t.Context()); return err }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})

	t.Run("iter_and_all", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/TCS/mf-holdings", url.Values{"page": {"1"}, "page_size": {"100"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"portfolio_date":"2026-11-01","fund_house":"A","scheme_name":"S1"}],"pagination":{"page":1,"page_size":100,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/mf-holdings", url.Values{"page": {"2"}, "page_size": {"100"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"portfolio_date":"2026-11-01","fund_house":"B","scheme_name":"S2"}],"pagination":{"page":2,"page_size":100,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.MFHoldings("TCS").Page(3).PageSize(5).All(t.Context())
		if err != nil {
			t.Fatalf("MFHoldings().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].SchemeName", items[0].SchemeName, "S1")
		assertEqual(t, "items[1].SchemeName", items[1].SchemeName, "S2")
	})
}

func TestStocksService_CorporateActions(t *testing.T) {
	t.Parallel()

	t.Run("defaults_action_type_canonicalization_and_decode", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/corporate-actions", url.Values{
					"action_type": {"scheme_of_arrangement"},
					"page":        {"2"},
					"page_size":   {"200"},
					"exchange":    {"NSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/corporate-actions", url.Values{
					"page":      {"1"},
					"page_size": {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"action_type": "dividend",
						"subject": "Dividend - Rs 10 Per Share",
						"ex_date": "2026-08-19",
						"record_date": "2026-08-19",
						"bc_start_date": null,
						"bc_end_date": null,
						"ratio_from": null,
						"ratio_to": null,
						"dividend_per_share": 10.0,
						"face_value": 10.0
					},
					{
						"action_type": "bonus",
						"subject": "Bonus 1:1",
						"ex_date": "2024-10-28",
						"record_date": "2024-10-28",
						"bc_start_date": "2024-10-29",
						"bc_end_date": "2024-10-30",
						"ratio_from": 1,
						"ratio_to": 1,
						"dividend_per_share": null,
						"face_value": 10.0
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 2, "total_pages": 1}
			}`)
		})

		base := c.Stocks.CorporateActions("RELIANCE")
		got, err := base.ActionType("  SCHEME_OF_ARRANGEMENT ").Page(2).PageSize(200).Exchange("nse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived CorporateActions().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertEqual(t, "Data[0].ActionType", got.Data[0].ActionType, "dividend")
		assertPtrEqual(t, "Data[0].ExDate", got.Data[0].ExDate, "2026-08-19")
		assertPtrEqual(t, "Data[0].DividendPerShare", got.Data[0].DividendPerShare, 10.0)
		assertNilPtr(t, "Data[0].RatioFrom", got.Data[0].RatioFrom)

		assertEqual(t, "Data[1].ActionType", got.Data[1].ActionType, "bonus")
		assertPtrEqual(t, "Data[1].BCStartDate", got.Data[1].BCStartDate, "2024-10-29")
		assertPtrEqual(t, "Data[1].BCEndDate", got.Data[1].BCEndDate, "2024-10-30")
		assertPtrEqual(t, "Data[1].RatioFrom", got.Data[1].RatioFrom, 1.0)
		assertPtrEqual(t, "Data[1].RatioTo", got.Data[1].RatioTo, 1.0)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base CorporateActions().Do() unexpected error: %v", err)
		}
	})

	t.Run("preference_bonus_filter_and_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks/TVSHLTD/corporate-actions", url.Values{
				"action_type": {"preference_bonus"},
				"page":        {"1"},
				"page_size":   {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"action_type": "preference_bonus",
						"subject": "Bonus Ncrps 46:1"
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 1, "total_pages": 1}
			}`)
		})

		got, err := c.Stocks.CorporateActions("TVSHLTD").ActionType(" PREFERENCE_BONUS ").Do(t.Context())
		if err != nil {
			t.Fatalf("CorporateActions().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		assertEqual(t, "Data[0].ActionType", got.Data[0].ActionType, "preference_bonus")
		assertEqual(t, "Data[0].Subject", got.Data[0].Subject, "Bonus Ncrps 46:1")
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksCorporateActions{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.CorporateActions("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.CorporateActions("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.CorporateActions("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.CorporateActions("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.CorporateActions("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.CorporateActions("TCS").PageSize(201).Do(t.Context()); return err }},
			{name: "invalid_action_type", call: func() error { _, err := c.Stocks.CorporateActions("TCS").ActionType("ipo").Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.CorporateActions("TCS").Exchange("BAD").Do(t.Context()); return err }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})

	t.Run("iter_and_all", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/TCS/corporate-actions", url.Values{"page": {"1"}, "page_size": {"200"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"action_type":"dividend","subject":"D1"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/corporate-actions", url.Values{"page": {"2"}, "page_size": {"200"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"action_type":"bonus","subject":"B1"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.CorporateActions("TCS").Page(5).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("CorporateActions().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].Subject", items[0].Subject, "D1")
		assertEqual(t, "items[1].Subject", items[1].Subject, "B1")
	})
}

func TestStocksService_BulkDeals(t *testing.T) {
	t.Parallel()

	t.Run("defaults_filters_decode_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/bulk-deals", url.Values{
					"buy_sell":  {"BUY"},
					"page":      {"2"},
					"page_size": {"200"},
					"exchange":  {"NSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/bulk-deals", url.Values{
					"page":      {"1"},
					"page_size": {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"deal_date": "2026-12-05",
						"client_name": "ALPHA FUND",
						"buy_sell": "BUY",
						"quantity": 500000,
						"avg_price": 2950.25,
						"remarks": "Bulk"
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 1, "total_pages": 1}
			}`)
		})

		base := c.Stocks.BulkDeals("RELIANCE")
		got, err := base.BuySell(" buy ").Page(2).PageSize(200).Exchange("nse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived BulkDeals().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		assertEqual(t, "Data[0].ClientName", got.Data[0].ClientName, "ALPHA FUND")
		assertPtrEqual(t, "Data[0].Quantity", got.Data[0].Quantity, int64(500000))
		assertPtrEqual(t, "Data[0].AvgPrice", got.Data[0].AvgPrice, 2950.25)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base BulkDeals().Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksBulkDeals{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.BulkDeals("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.BulkDeals("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.BulkDeals("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.BulkDeals("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.BulkDeals("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.BulkDeals("TCS").PageSize(201).Do(t.Context()); return err }},
			{name: "invalid_buy_sell", call: func() error { _, err := c.Stocks.BulkDeals("TCS").BuySell("HOLD").Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.BulkDeals("TCS").Exchange("BAD").Do(t.Context()); return err }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})

	t.Run("iter_and_all", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/TCS/bulk-deals", url.Values{"page": {"1"}, "page_size": {"200"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-05","client_name":"B1","buy_sell":"BUY"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/bulk-deals", url.Values{"page": {"2"}, "page_size": {"200"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"B2","buy_sell":"SELL"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.BulkDeals("TCS").Page(3).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("BulkDeals().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].ClientName", items[0].ClientName, "B1")
		assertEqual(t, "items[1].ClientName", items[1].ClientName, "B2")
	})
}

func TestStocksService_BlockDeals(t *testing.T) {
	t.Parallel()

	t.Run("defaults_filters_decode_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/TCS/block-deals", url.Values{
					"buy_sell":  {"SELL"},
					"page":      {"2"},
					"page_size": {"200"},
					"exchange":  {"BSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/TCS/block-deals", url.Values{
					"page":      {"1"},
					"page_size": {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"deal_date": "2026-12-05",
						"client_name": "BETA FUND",
						"buy_sell": "SELL",
						"quantity": 100000,
						"avg_price": 4100.0,
						"remarks": null
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 1, "total_pages": 1}
			}`)
		})

		base := c.Stocks.BlockDeals("TCS")
		got, err := base.BuySell("sell").Page(2).PageSize(200).Exchange("bse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived BlockDeals().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		assertEqual(t, "Data[0].ClientName", got.Data[0].ClientName, "BETA FUND")
		assertNilPtr(t, "Data[0].Remarks", got.Data[0].Remarks)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base BlockDeals().Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksBlockDeals{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.BlockDeals("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.BlockDeals("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.BlockDeals("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.BlockDeals("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.BlockDeals("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.BlockDeals("TCS").PageSize(201).Do(t.Context()); return err }},
			{name: "invalid_buy_sell", call: func() error { _, err := c.Stocks.BlockDeals("TCS").BuySell("BAD").Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.BlockDeals("TCS").Exchange("BAD").Do(t.Context()); return err }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})

	t.Run("iter_and_all", func(t *testing.T) {
		t.Parallel()

		var pages []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			assertRequest(t, r, "/v1/stocks/TCS/block-deals", url.Values{"page": {page}, "page_size": {"200"}}, true)
			if page == "1" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-05","client_name":"K1","buy_sell":"BUY"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"deal_date":"2026-12-04","client_name":"K2","buy_sell":"SELL"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
		})

		items, err := c.Stocks.BlockDeals("TCS").Page(4).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("BlockDeals().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		if !slices.Equal(pages, []string{"1", "2"}) {
			t.Errorf("All() fetched pages = %v, want [1 2]", pages)
		}
	})
}

func TestStocksService_InsiderTrades(t *testing.T) {
	t.Parallel()

	t.Run("defaults_filters_decode_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/BAJAJFINSV/insider-trades", url.Values{
					"transaction_type": {"acquisition"},
					"promoters_only":   {"true"},
					"page":             {"2"},
					"page_size":        {"200"},
					"exchange":         {"NSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/BAJAJFINSV/insider-trades", url.Values{
					"promoters_only": {"false"},
					"page":           {"1"},
					"page_size":      {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"acquirer_name": "Bajaj Holdings",
						"person_category": "Promoter Group",
						"is_promoter": true,
						"transaction_type": "acquisition",
						"quantity": 50000,
						"value": 85000000.0,
						"shares_before_pct": 39.1,
						"shares_after_pct": 39.2,
						"mode": "Market Purchase",
						"regulation": "7(2)",
						"intimation_date": "2026-12-05",
						"acquisition_from_date": "2026-12-03",
						"acquisition_to_date": "2026-12-04",
						"remarks": "PIT disclosure"
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 1, "total_pages": 1}
			}`)
		})

		base := c.Stocks.InsiderTrades("BAJAJFINSV")
		got, err := base.
			TransactionType("  ACQUISITION ").
			PromotersOnly(true).
			Page(2).
			PageSize(200).
			Exchange("nse").
			Do(t.Context())
		if err != nil {
			t.Fatalf("derived InsiderTrades().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		it := got.Data[0]
		assertEqual(t, "AcquirerName", it.AcquirerName, "Bajaj Holdings")
		assertPtrEqual(t, "PersonCategory", it.PersonCategory, "Promoter Group")
		assertEqual(t, "IsPromoter", it.IsPromoter, true)
		assertEqual(t, "TransactionType", it.TransactionType, "acquisition")
		assertPtrEqual(t, "Quantity", it.Quantity, int64(50000))
		assertPtrEqual(t, "Value", it.Value, 85000000.0)
		assertPtrEqual(t, "IntimationDate", it.IntimationDate, "2026-12-05")

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base InsiderTrades().Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksInsiderTrades{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.InsiderTrades("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.InsiderTrades("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.InsiderTrades("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.InsiderTrades("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.InsiderTrades("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.InsiderTrades("TCS").PageSize(201).Do(t.Context()); return err }},
			{name: "invalid_transaction_type", call: func() error {
				_, err := c.Stocks.InsiderTrades("TCS").TransactionType("pledge").Do(t.Context())
				return err
			}},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.InsiderTrades("TCS").Exchange("BAD").Do(t.Context()); return err }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if err := tc.call(); !errors.Is(err, bharatstock.ErrInvalidArgument) {
					t.Errorf("%s err = %v, want ErrInvalidArgument", tc.name, err)
				}
			})
		}
	})

	t.Run("iter_and_all", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/TCS/insider-trades", url.Values{
					"promoters_only": {"false"},
					"page":           {"1"},
					"page_size":      {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"acquirer_name":"A1","is_promoter":false,"transaction_type":"acquisition"}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/insider-trades", url.Values{
					"promoters_only": {"false"},
					"page":           {"2"},
					"page_size":      {"200"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"acquirer_name":"A2","is_promoter":true,"transaction_type":"disposal"}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.InsiderTrades("TCS").Page(3).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("InsiderTrades().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].AcquirerName", items[0].AcquirerName, "A1")
		assertEqual(t, "items[1].AcquirerName", items[1].AcquirerName, "A2")
	})
}
