package bharatstock_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/avr-main/bharatstock-go"
)

func TestStocksService_List_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks", url.Values{
				"page":        {"1"},
				"page_size":   {"50"},
				"active_only": {"true"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"symbol": "RELIANCE",
						"isin": "INE002A01018",
						"company_name": "Reliance Industries Ltd",
						"sector": "Oil Gas & Consumable Fuels",
						"exchange": "NSE",
						"is_active": true,
						"last_trading_date": null,
						"delisting_date": null,
						"market_cap": 19850000000000,
						"market_cap_rank": 1,
						"data_coverage": {
							"financials_quarterly_current": true,
							"financials_annual": true,
							"financials_quarterly_historical_only": false,
							"sector_industry": true,
							"daily_prices": true,
							"corporate_actions": true
						}
					},
					{
						"symbol": "KFA",
						"isin": "INE438A01022",
						"company_name": "Kingfisher Airlines Ltd",
						"sector": null,
						"exchange": "NSE",
						"is_active": false,
						"last_trading_date": "2015-06-22",
						"delisting_date": "2018-05-30",
						"market_cap": null,
						"market_cap_rank": null,
						"data_coverage": null
					},
					{
						"symbol": "OLDCO",
						"isin": "INE000A00000",
						"company_name": "Old Co Ltd",
						"sector": null,
						"exchange": "BSE",
						"is_active": false,
						"last_trading_date": "2023-11-10",
						"delisting_date": null,
						"market_cap": null,
						"market_cap_rank": null,
						"data_coverage": null
					}
				],
				"pagination": {"page": 1, "page_size": 50, "total_items": 3, "total_pages": 1}
			}`)
		})

		got, err := c.Stocks.List().Do(t.Context())
		if err != nil {
			t.Fatalf("Stocks.List().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 3)
		assertEqual(t, "Pagination", got.Pagination, bharatstock.Pagination{
			Page: 1, PageSize: 50, TotalItems: 3, TotalPages: 1,
		})

		first := got.Data[0]
		assertEqual(t, "Data[0].Symbol", first.Symbol, "RELIANCE")
		assertEqual(t, "Data[0].ISIN", first.ISIN, "INE002A01018")
		assertEqual(t, "Data[0].CompanyName", first.CompanyName, "Reliance Industries Ltd")
		assertPtrEqual(t, "Data[0].Sector", first.Sector, "Oil Gas & Consumable Fuels")
		assertEqual(t, "Data[0].Exchange", first.Exchange, "NSE")
		assertEqual(t, "Data[0].IsActive", first.IsActive, true)
		assertNilPtr(t, "Data[0].LastTradingDate", first.LastTradingDate)
		assertNilPtr(t, "Data[0].DelistingDate", first.DelistingDate)
		assertPtrEqual(t, "Data[0].MarketCap", first.MarketCap, 19850000000000.0)
		assertPtrEqual(t, "Data[0].MarketCapRank", first.MarketCapRank, 1)
		if first.DataCoverage == nil {
			t.Fatal("Data[0].DataCoverage = nil, want non-nil")
		}
		assertEqual(t, "Data[0].DataCoverage", *first.DataCoverage, bharatstock.DataCoverage{
			FinancialsQuarterlyCurrent:        true,
			FinancialsAnnual:                  true,
			FinancialsQuarterlyHistoricalOnly: false,
			SectorIndustry:                    true,
			DailyPrices:                       true,
			CorporateActions:                  true,
		})

		second := got.Data[1]
		assertEqual(t, "Data[1].Symbol", second.Symbol, "KFA")
		assertEqual(t, "Data[1].IsActive", second.IsActive, false)
		assertPtrEqual(t, "Data[1].LastTradingDate", second.LastTradingDate, "2015-06-22")
		assertPtrEqual(t, "Data[1].DelistingDate", second.DelistingDate, "2018-05-30")
		assertNilPtr(t, "Data[1].Sector", second.Sector)
		assertNilPtr(t, "Data[1].MarketCap", second.MarketCap)
		assertNilPtr(t, "Data[1].MarketCapRank", second.MarketCapRank)
		assertNilPtr(t, "Data[1].DataCoverage", second.DataCoverage)

		third := got.Data[2]
		assertEqual(t, "Data[2].Symbol", third.Symbol, "OLDCO")
		assertEqual(t, "Data[2].IsActive", third.IsActive, false)
		assertPtrEqual(t, "Data[2].LastTradingDate", third.LastTradingDate, "2023-11-10")
		assertNilPtr(t, "Data[2].DelistingDate", third.DelistingDate)
	})

	t.Run("filters_preserve_sector_case_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks", url.Values{
					"page":        {"2"},
					"page_size":   {"200"},
					"active_only": {"false"},
					"q":           {"Tata"},
					"sector":      {"Information Technology"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks", url.Values{
					"page":        {"1"},
					"page_size":   {"50"},
					"active_only": {"true"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
		})

		base := c.Stocks.List()
		if _, err := base.Query(" Tata ").Sector(" Information Technology ").ActiveOnly(false).Page(2).PageSize(200).Do(t.Context()); err != nil {
			t.Fatalf("derived Stocks.List().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Stocks.List().Do() unexpected error: %v", err)
		}
	})

	t.Run("status_and_trading_on_encoding_and_immutability", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			build     func(base bharatstock.RequestStocksList) bharatstock.RequestStocksList
			wantQuery url.Values
		}{
			{
				name: "status_listed_omits_active_only",
				build: func(base bharatstock.RequestStocksList) bharatstock.RequestStocksList {
					return base.Status("listed")
				},
				wantQuery: url.Values{
					"page":      {"1"},
					"page_size": {"50"},
					"status":    {"listed"},
				},
			},
			{
				name: "status_delisted_normalizes_case_and_replaces_active_only",
				build: func(base bharatstock.RequestStocksList) bharatstock.RequestStocksList {
					return base.ActiveOnly(false).Status("  DELISTED ")
				},
				wantQuery: url.Values{
					"page":      {"1"},
					"page_size": {"50"},
					"status":    {"delisted"},
				},
			},
			{
				name: "status_keeps_precedence_when_active_only_chained_after",
				build: func(base bharatstock.RequestStocksList) bharatstock.RequestStocksList {
					return base.Status("listed").ActiveOnly(false)
				},
				wantQuery: url.Values{
					"page":      {"1"},
					"page_size": {"50"},
					"status":    {"listed"},
				},
			},
			{
				name: "trading_on_trimmed_with_default_active_only",
				build: func(base bharatstock.RequestStocksList) bharatstock.RequestStocksList {
					return base.TradingOn(" 2018-03-15 ")
				},
				wantQuery: url.Values{
					"page":        {"1"},
					"page_size":   {"50"},
					"active_only": {"true"},
					"trading_on":  {"2018-03-15"},
				},
			},
			{
				name: "status_and_trading_on_combined",
				build: func(base bharatstock.RequestStocksList) bharatstock.RequestStocksList {
					return base.Status("delisted").TradingOn("2018-03-15")
				},
				wantQuery: url.Values{
					"page":       {"1"},
					"page_size":  {"50"},
					"status":     {"delisted"},
					"trading_on": {"2018-03-15"},
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var calls atomic.Int32
				c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if calls.Add(1) == 1 {
						assertRequest(t, r, "/v1/stocks", tc.wantQuery, true)
					} else {
						assertRequest(t, r, "/v1/stocks", url.Values{
							"page":        {"1"},
							"page_size":   {"50"},
							"active_only": {"true"},
						}, true)
					}
					writeJSON(t, w, http.StatusOK, `{"data":[],"pagination":{"page":1,"page_size":50,"total_items":0,"total_pages":0}}`)
				})

				base := c.Stocks.List()
				if _, err := tc.build(base).Do(t.Context()); err != nil {
					t.Fatalf("derived Stocks.List().Do() unexpected error: %v", err)
				}
				if _, err := base.Do(t.Context()); err != nil {
					t.Fatalf("base Stocks.List().Do() unexpected error: %v", err)
				}
			})
		}
	})

	t.Run("trading_on_403_forbidden", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusForbidden, `{"detail":"trading_on requires Developer plan"}`)
		})

		_, err := c.Stocks.List().TradingOn("2018-03-15").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrForbidden) {
			t.Fatalf("Stocks.List().TradingOn().Do() err = %v, want ErrForbidden", err)
		}
	})
}

func TestStocksService_List_ValidationAndIter(t *testing.T) {
	t.Parallel()

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksList{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.List().Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.List().Do(nil)
				return err
			}},
			{name: "page_zero", call: func() error { _, err := c.Stocks.List().Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.List().PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.List().PageSize(201).Do(t.Context()); return err }},
			{name: "empty_query", call: func() error { _, err := c.Stocks.List().Query("  ").Do(t.Context()); return err }},
			{name: "empty_sector", call: func() error { _, err := c.Stocks.List().Sector("").Do(t.Context()); return err }},
			{name: "empty_status", call: func() error { _, err := c.Stocks.List().Status("").Do(t.Context()); return err }},
			{name: "invalid_status", call: func() error { _, err := c.Stocks.List().Status("active").Do(t.Context()); return err }},
			{name: "empty_trading_on", call: func() error { _, err := c.Stocks.List().TradingOn("  ").Do(t.Context()); return err }},
			{name: "unpadded_trading_on", call: func() error { _, err := c.Stocks.List().TradingOn("2018-3-15").Do(t.Context()); return err }},
			{name: "invalid_calendar_trading_on", call: func() error { _, err := c.Stocks.List().TradingOn("2018-02-30").Do(t.Context()); return err }},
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
				assertRequest(t, r, "/v1/stocks", url.Values{
					"page":        {"1"},
					"page_size":   {"200"},
					"active_only": {"true"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"RELIANCE","isin":"I1","company_name":"R","exchange":"NSE","is_active":true}],"pagination":{"page":1,"page_size":200,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks", url.Values{
					"page":        {"2"},
					"page_size":   {"200"},
					"active_only": {"true"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"symbol":"TCS","isin":"I2","company_name":"T","exchange":"NSE","is_active":true}],"pagination":{"page":2,"page_size":200,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.List().Page(5).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("Stocks.List().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].Symbol", items[0].Symbol, "RELIANCE")
		assertEqual(t, "items[1].Symbol", items[1].Symbol, "TCS")
	})
}

func TestStocksService_Get(t *testing.T) {
	t.Parallel()

	t.Run("success_nested_snapshots_and_path_escaping", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks/M&M", url.Values{
				"exchange": {"NSE"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"symbol": "M&M",
				"isin": "INE101A01026",
				"company_name": "Mahindra & Mahindra Ltd",
				"sector": "Automobile and Auto Components",
				"exchange": "NSE",
				"is_active": true,
				"market_cap": 3500000000000,
				"market_cap_rank": 15,
				"data_coverage": {
					"financials_quarterly_current": true,
					"financials_annual": true,
					"financials_quarterly_historical_only": false,
					"sector_industry": true,
					"daily_prices": true,
					"corporate_actions": true
				},
				"industry": "Passenger Cars & Utility Vehicles",
				"listing_date": "1996-01-03",
				"face_value": 5.0,
				"latest_price": {
					"trade_date": "2026-12-07",
					"open": 2900.0,
					"high": 2960.5,
					"low": 2890.0,
					"close": 2950.25,
					"prev_close": 2910.0,
					"volume": 3100000,
					"delivery_pct": 54.2
				},
				"metrics": {
					"price": 2950.25,
					"market_cap": 350000.0,
					"pe_ratio": 28.4,
					"shares_outstanding": 1243528831,
					"computed_at": "2026-12-08",
					"last_trade_date": "2026-12-07",
					"price_stale": false
				},
				"mf_holdings_summary": {
					"portfolio_date": "2026-11-01",
					"total_schemes": 320,
					"total_fund_houses": 41,
					"total_value_cr": 48500.75,
					"top_holders": [
						{
							"portfolio_date": "2026-11-01",
							"fund_house": "SBI Mutual Fund",
							"scheme_name": "SBI Nifty 50 ETF",
							"quantity": 1200000,
							"market_value_cr": 354.0,
							"pct_of_aum": 2.45,
							"quantity_change": 15000
						}
					]
				}
			}`)
		})

		got, err := c.Stocks.Get("  M&M  ").Exchange(" nse ").Do(t.Context())
		if err != nil {
			t.Fatalf("Stocks.Get().Do() unexpected error: %v", err)
		}
		assertEqual(t, "Symbol", got.Symbol, "M&M")
		assertNilPtr(t, "LastTradingDate", got.LastTradingDate)
		assertNilPtr(t, "DelistingDate", got.DelistingDate)
		assertPtrEqual(t, "Industry", got.Industry, "Passenger Cars & Utility Vehicles")
		assertPtrEqual(t, "ListingDate", got.ListingDate, "1996-01-03")
		assertPtrEqual(t, "FaceValue", got.FaceValue, 5.0)

		if got.LatestPrice == nil {
			t.Fatal("LatestPrice = nil, want non-nil")
		}
		assertEqual(t, "LatestPrice.TradeDate", got.LatestPrice.TradeDate, "2026-12-07")
		assertPtrEqual(t, "LatestPrice.Close", got.LatestPrice.Close, 2950.25)
		assertPtrEqual(t, "LatestPrice.Volume", got.LatestPrice.Volume, int64(3100000))
		assertPtrEqual(t, "LatestPrice.DeliveryPct", got.LatestPrice.DeliveryPct, 54.2)

		if got.Metrics == nil {
			t.Fatal("Metrics = nil, want non-nil")
		}
		assertPtrEqual(t, "Metrics.PERatio", got.Metrics.PERatio, 28.4)
		assertPtrEqual(t, "Metrics.SharesOutstanding", got.Metrics.SharesOutstanding, 1243528831.0)
		assertPtrEqual(t, "Metrics.PriceStale", got.Metrics.PriceStale, false)

		if got.MFHoldingsSummary == nil {
			t.Fatal("MFHoldingsSummary = nil, want non-nil")
		}
		assertEqual(t, "MFHoldingsSummary.TotalSchemes", got.MFHoldingsSummary.TotalSchemes, 320)
		assertEqual(t, "MFHoldingsSummary.TotalFundHouses", got.MFHoldingsSummary.TotalFundHouses, 41)
		assertPtrEqual(t, "MFHoldingsSummary.TotalValueCr", got.MFHoldingsSummary.TotalValueCr, 48500.75)
		assertEqual(t, "len(TopHolders)", len(got.MFHoldingsSummary.TopHolders), 1)
		assertPtrEqual(t, "TopHolders[0].QuantityChange", got.MFHoldingsSummary.TopHolders[0].QuantityChange, int64(15000))
	})

	t.Run("no_exchange_omits_query_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/INE0N6U01018", url.Values{"exchange": {"BSE"}}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/INE0N6U01018", nil, true)
			}
			writeJSON(t, w, http.StatusOK, `{"symbol":"TEST","isin":"INE0N6U01018","company_name":"Test","exchange":"BSE","is_active":true}`)
		})

		base := c.Stocks.Get("INE0N6U01018")
		if _, err := base.Exchange("bse").Do(t.Context()); err != nil {
			t.Fatalf("derived Stocks.Get().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Stocks.Get().Do() unexpected error: %v", err)
		}
	})

	t.Run("delisted_dates_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks/INE438A01022", nil, true)
			writeJSON(t, w, http.StatusOK, `{
				"symbol": "KFA",
				"isin": "INE438A01022",
				"company_name": "Kingfisher Airlines Ltd",
				"exchange": "NSE",
				"is_active": false,
				"last_trading_date": "2015-06-22",
				"delisting_date": "2018-05-30"
			}`)
		})

		got, err := c.Stocks.Get("INE438A01022").Do(t.Context())
		if err != nil {
			t.Fatalf("Stocks.Get().Do() unexpected error: %v", err)
		}
		assertEqual(t, "IsActive", got.IsActive, false)
		assertPtrEqual(t, "LastTradingDate", got.LastTradingDate, "2015-06-22")
		assertPtrEqual(t, "DelistingDate", got.DelistingDate, "2018-05-30")
	})

	t.Run("api_not_found", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusNotFound, `{"detail":"ticker not found"}`)
		})

		_, err := c.Stocks.Get("UNKNOWN").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrNotFound) {
			t.Fatalf("Stocks.Get().Do() err = %v, want ErrNotFound", err)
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
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksGet{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Get("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Get("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.Get("").Do(t.Context()); return err }},
			{name: "double_dot_ticker", call: func() error { _, err := c.Stocks.Get("..").Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.Get("TCS").Exchange("NYSE").Do(t.Context()); return err }},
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

func TestStocksService_Quotes(t *testing.T) {
	t.Parallel()

	t.Run("splits_commas_adds_symbols_immutably_and_decodes_found_and_missing", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/quotes", url.Values{
					"symbols": {"RELIANCE,TCS,INFY,MISSING"},
				}, true)
				writeJSON(t, w, http.StatusOK, `[
					{
						"symbol": "RELIANCE",
						"company_name": "Reliance Industries Ltd",
						"trade_date": "2026-12-07",
						"open": 2910.0,
						"high": 2960.0,
						"low": 2905.0,
						"close": 2950.5,
						"prev_close": 2900.0,
						"change_pct": 1.74,
						"volume": 8500000,
						"price_stale": false,
						"found": true
					},
					{
						"symbol": "MISSING",
						"company_name": null,
						"trade_date": null,
						"open": null,
						"high": null,
						"low": null,
						"close": null,
						"prev_close": null,
						"change_pct": null,
						"volume": null,
						"price_stale": null,
						"found": false
					}
				]`)
			case 2:
				// Base builder must remain unaffected by caller slice mutation or derived Add calls.
				assertRequest(t, r, "/v1/stocks/quotes", url.Values{
					"symbols": {"RELIANCE,TCS"},
				}, true)
				writeJSON(t, w, http.StatusOK, `[]`)
			}
		})

		initial := []string{" RELIANCE , TCS "}
		base := c.Stocks.Quotes(initial...)
		initial[0] = "MUTATED"

		derived := base.Add().Add(" INFY ", "MISSING")
		got, err := derived.Do(t.Context())
		if err != nil {
			t.Fatalf("derived Stocks.Quotes().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(got)", len(got), 2)
		assertEqual(t, "got[0].Symbol", got[0].Symbol, "RELIANCE")
		assertEqual(t, "got[0].Found", got[0].Found, true)
		assertPtrEqual(t, "got[0].Close", got[0].Close, 2950.5)
		assertPtrEqual(t, "got[0].ChangePct", got[0].ChangePct, 1.74)
		assertPtrEqual(t, "got[0].Volume", got[0].Volume, int64(8500000))
		assertPtrEqual(t, "got[0].PriceStale", got[0].PriceStale, false)

		assertEqual(t, "got[1].Symbol", got[1].Symbol, "MISSING")
		assertEqual(t, "got[1].Found", got[1].Found, false)
		assertNilPtr(t, "got[1].CompanyName", got[1].CompanyName)
		assertNilPtr(t, "got[1].Close", got[1].Close)
		assertNilPtr(t, "got[1].PriceStale", got[1].PriceStale)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Stocks.Quotes().Do() unexpected error: %v", err)
		}
	})

	t.Run("accepts_max_50_symbols", func(t *testing.T) {
		t.Parallel()

		syms := make([]string, 50)
		for i := range syms {
			syms[i] = fmt.Sprintf("SYM%d", i+1)
		}
		want := strings.Join(syms, ",")

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks/quotes", url.Values{"symbols": {want}}, true)
			writeJSON(t, w, http.StatusOK, `[]`)
		})

		if _, err := c.Stocks.Quotes(syms...).Do(t.Context()); err != nil {
			t.Fatalf("Stocks.Quotes(50 symbols).Do() unexpected error: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		c := newUnreachableClient(t)
		var nilSvc *bharatstock.StocksService

		tooMany := make([]string, 51)
		for i := range tooMany {
			tooMany[i] = fmt.Sprintf("S%d", i+1)
		}

		for _, tc := range []struct {
			name string
			call func() error
		}{
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksQuotes{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Quotes("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Quotes("TCS").Do(nil)
				return err
			}},
			{name: "no_symbols", call: func() error { _, err := c.Stocks.Quotes().Do(t.Context()); return err }},
			{name: "empty_symbol", call: func() error { _, err := c.Stocks.Quotes("").Do(t.Context()); return err }},
			{name: "trailing_comma_empty_part", call: func() error { _, err := c.Stocks.Quotes("RELIANCE,").Do(t.Context()); return err }},
			{name: "whitespace_part_in_csv", call: func() error { _, err := c.Stocks.Quotes("RELIANCE, ,TCS").Do(t.Context()); return err }},
			{name: "above_max_50", call: func() error { _, err := c.Stocks.Quotes(tooMany...).Do(t.Context()); return err }},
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

func TestStocksService_Compare(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks/compare", url.Values{
				"sector": {"Financial Services"},
				"sort":   {"market_cap"},
				"limit":  {"20"},
			}, true)
			writeJSON(t, w, http.StatusOK, `[
				{
					"symbol": "HDFCBANK",
					"company_name": "HDFC Bank Ltd",
					"sector": "Financial Services",
					"price": 1750.5,
					"market_cap": 1335000.0,
					"pe_ratio": 19.2,
					"pb_ratio": 2.8,
					"roe": 16.5,
					"roce": 7.8,
					"eps": 91.1
				},
				{
					"symbol": "SMALLFIN",
					"company_name": "Small Fin Ltd",
					"sector": null,
					"price": null,
					"market_cap": null,
					"pe_ratio": null,
					"pb_ratio": null,
					"roe": null,
					"roce": null,
					"eps": null
				}
			]`)
		})

		got, err := c.Stocks.Compare("  Financial Services  ").Do(t.Context())
		if err != nil {
			t.Fatalf("Stocks.Compare().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(got)", len(got), 2)
		assertEqual(t, "got[0].Symbol", got[0].Symbol, "HDFCBANK")
		assertPtrEqual(t, "got[0].MarketCap", got[0].MarketCap, 1335000.0)
		assertPtrEqual(t, "got[0].PERatio", got[0].PERatio, 19.2)
		assertPtrEqual(t, "got[0].PBRatio", got[0].PBRatio, 2.8)
		assertPtrEqual(t, "got[0].ROE", got[0].ROE, 16.5)
		assertPtrEqual(t, "got[0].ROCE", got[0].ROCE, 7.8)
		assertPtrEqual(t, "got[0].EPS", got[0].EPS, 91.1)

		assertNilPtr(t, "got[1].PERatio", got[1].PERatio)
	})

	t.Run("custom_sort_limit_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/compare", url.Values{
					"sector": {"IT"},
					"sort":   {"roce"},
					"limit":  {"100"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/compare", url.Values{
					"sector": {"IT"},
					"sort":   {"market_cap"},
					"limit":  {"20"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `[]`)
		})

		base := c.Stocks.Compare("IT")
		if _, err := base.Sort(" ROCE ").Limit(100).Do(t.Context()); err != nil {
			t.Fatalf("derived Stocks.Compare().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Stocks.Compare().Do() unexpected error: %v", err)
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
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksCompare{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Compare("IT").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Compare("IT").Do(nil)
				return err
			}},
			{name: "empty_sector", call: func() error { _, err := c.Stocks.Compare("  ").Do(t.Context()); return err }},
			{name: "invalid_sort", call: func() error { _, err := c.Stocks.Compare("IT").Sort("eps").Do(t.Context()); return err }},
			{name: "limit_zero", call: func() error { _, err := c.Stocks.Compare("IT").Limit(0).Do(t.Context()); return err }},
			{name: "limit_above_max", call: func() error { _, err := c.Stocks.Compare("IT").Limit(101).Do(t.Context()); return err }},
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

func TestStocksService_Ratios(t *testing.T) {
	t.Parallel()

	t.Run("success_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/ratios", url.Values{"exchange": {"BSE"}}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/ratios", nil, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"as_of_date": "2026-12-07",
				"price": 2950.5,
				"market_cap": 1995000.0,
				"shares_outstanding": 6766000000,
				"pe_ratio": 27.5,
				"pb_ratio": 2.4,
				"book_value_per_share": 1229.0,
				"eps": 107.3,
				"roe": 9.8,
				"roce": 10.4,
				"dividend_yield": 0.35,
				"face_value": 10.0,
				"week_52_high": 3217.9,
				"week_52_low": 2220.3,
				"last_trade_date": "2026-12-07",
				"price_stale": false,
				"financials_period_type": "annual",
				"financials_fiscal_year": "FY26"
			}`)
		})

		base := c.Stocks.Ratios("  RELIANCE  ")
		got, err := base.Exchange("bse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived Stocks.Ratios().Do() unexpected error: %v", err)
		}
		assertEqual(t, "AsOfDate", got.AsOfDate, "2026-12-07")
		assertPtrEqual(t, "Price", got.Price, 2950.5)
		assertPtrEqual(t, "MarketCap", got.MarketCap, 1995000.0)
		assertPtrEqual(t, "PERatio", got.PERatio, 27.5)
		assertPtrEqual(t, "Week52High", got.Week52High, 3217.9)
		assertPtrEqual(t, "Week52Low", got.Week52Low, 2220.3)
		assertPtrEqual(t, "PriceStale", got.PriceStale, false)
		assertPtrEqual(t, "FinancialsPeriodType", got.FinancialsPeriodType, "annual")
		assertPtrEqual(t, "FinancialsFiscalYear", got.FinancialsFiscalYear, "FY26")

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Stocks.Ratios().Do() unexpected error: %v", err)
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
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksRatios{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Ratios("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Ratios("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.Ratios("").Do(t.Context()); return err }},
			{name: "dot_ticker", call: func() error { _, err := c.Stocks.Ratios(".").Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.Ratios("TCS").Exchange("MCX").Do(t.Context()); return err }},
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

func TestStocksService_Prices(t *testing.T) {
	t.Parallel()

	t.Run("defaults_full_decode_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/prices", url.Values{
					"from":      {"2026-01-01"},
					"to":        {"2026-12-07"},
					"page":      {"2"},
					"page_size": {"1000"},
					"exchange":  {"NSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/prices", url.Values{
					"page":      {"1"},
					"page_size": {"100"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"trade_date": "2026-12-07",
						"open": 2910.0,
						"high": 2960.0,
						"low": 2905.0,
						"close": 2950.5,
						"prev_close": 2900.0,
						"volume": 8500000,
						"turnover_lakhs": 250000.5,
						"num_trades": 145000,
						"delivery_qty": 4250000,
						"delivery_pct": 50.0,
						"adjusted_close": 2950.5,
						"adjustment_factor": 1.0
					}
				],
				"pagination": {"page": 1, "page_size": 100, "total_items": 1, "total_pages": 1}
			}`)
		})

		base := c.Stocks.Prices("RELIANCE")
		got, err := base.From("2026-01-01").To("2026-12-07").Page(2).PageSize(1000).Exchange("nse").Do(t.Context())
		if err != nil {
			t.Fatalf("derived Stocks.Prices().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		pt := got.Data[0]
		assertEqual(t, "TradeDate", pt.TradeDate, "2026-12-07")
		assertPtrEqual(t, "TurnoverLakhs", pt.TurnoverLakhs, 250000.5)
		assertPtrEqual(t, "NumTrades", pt.NumTrades, int64(145000))
		assertPtrEqual(t, "DeliveryQty", pt.DeliveryQty, int64(4250000))
		assertPtrEqual(t, "AdjustedClose", pt.AdjustedClose, 2950.5)
		assertPtrEqual(t, "AdjustmentFactor", pt.AdjustmentFactor, 1.0)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Stocks.Prices().Do() unexpected error: %v", err)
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
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksPrices{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Prices("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Prices("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.Prices("").Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.Prices("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.Prices("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.Prices("TCS").PageSize(1001).Do(t.Context()); return err }},
			{name: "invalid_from", call: func() error { _, err := c.Stocks.Prices("TCS").From("bad").Do(t.Context()); return err }},
			{name: "from_after_to", call: func() error {
				_, err := c.Stocks.Prices("TCS").From("2026-12-08").To("2026-12-07").Do(t.Context())
				return err
			}},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.Prices("TCS").Exchange("BAD").Do(t.Context()); return err }},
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
				assertRequest(t, r, "/v1/stocks/TCS/prices", url.Values{"page": {"1"}, "page_size": {"1000"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-12-07"}],"pagination":{"page":1,"page_size":1000,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/prices", url.Values{"page": {"2"}, "page_size": {"1000"}}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-12-06"}],"pagination":{"page":2,"page_size":1000,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.Prices("TCS").Page(3).PageSize(20).All(t.Context())
		if err != nil {
			t.Fatalf("Stocks.Prices().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].TradeDate", items[0].TradeDate, "2026-12-07")
		assertEqual(t, "items[1].TradeDate", items[1].TradeDate, "2026-12-06")
	})
}

func TestStocksService_TechnicalIndicators(t *testing.T) {
	t.Parallel()

	t.Run("defaults_custom_periods_and_decode", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/stocks/RELIANCE/technical-indicators", url.Values{
					"sma_period": {"50"},
					"ema_period": {"200"},
					"rsi_period": {"2"},
					"from":       {"2026-01-01"},
					"to":         {"2026-12-07"},
					"page":       {"2"},
					"page_size":  {"1000"},
					"exchange":   {"NSE"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/stocks/RELIANCE/technical-indicators", url.Values{
					"sma_period": {"20"},
					"ema_period": {"20"},
					"rsi_period": {"14"},
					"page":       {"1"},
					"page_size":  {"100"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"trade_date": "2026-12-07",
						"close": 2950.5,
						"sma": 2910.2,
						"ema": 2925.4,
						"rsi": 61.8,
						"macd": 12.5,
						"macd_signal": 10.1,
						"macd_histogram": 2.4
					},
					{
						"trade_date": "2026-01-01",
						"close": 2500.0,
						"sma": null,
						"ema": null,
						"rsi": null,
						"macd": null,
						"macd_signal": null,
						"macd_histogram": null
					}
				],
				"pagination": {"page": 1, "page_size": 100, "total_items": 2, "total_pages": 1}
			}`)
		})

		base := c.Stocks.TechnicalIndicators("RELIANCE")
		got, err := base.
			SMAPeriod(50).
			EMAPeriod(200).
			RSIPeriod(2).
			From("2026-01-01").
			To("2026-12-07").
			Page(2).
			PageSize(1000).
			Exchange("NSE").
			Do(t.Context())
		if err != nil {
			t.Fatalf("derived TechnicalIndicators().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)
		assertPtrEqual(t, "Data[0].SMA", got.Data[0].SMA, 2910.2)
		assertPtrEqual(t, "Data[0].EMA", got.Data[0].EMA, 2925.4)
		assertPtrEqual(t, "Data[0].RSI", got.Data[0].RSI, 61.8)
		assertPtrEqual(t, "Data[0].MACD", got.Data[0].MACD, 12.5)
		assertPtrEqual(t, "Data[0].MACDSignal", got.Data[0].MACDSignal, 10.1)
		assertPtrEqual(t, "Data[0].MACDHistogram", got.Data[0].MACDHistogram, 2.4)
		assertNilPtr(t, "Data[1].SMA", got.Data[1].SMA)
		assertNilPtr(t, "Data[1].MACD", got.Data[1].MACD)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base TechnicalIndicators().Do() unexpected error: %v", err)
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
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksTechnicalIndicators{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.TechnicalIndicators("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.TechnicalIndicators("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.TechnicalIndicators("").Do(t.Context()); return err }},
			{name: "sma_below_min", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").SMAPeriod(1).Do(t.Context()); return err }},
			{name: "sma_above_max", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").SMAPeriod(201).Do(t.Context()); return err }},
			{name: "ema_below_min", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").EMAPeriod(1).Do(t.Context()); return err }},
			{name: "ema_above_max", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").EMAPeriod(201).Do(t.Context()); return err }},
			{name: "rsi_below_min", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").RSIPeriod(1).Do(t.Context()); return err }},
			{name: "rsi_above_max", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").RSIPeriod(101).Do(t.Context()); return err }},
			{name: "page_zero", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.TechnicalIndicators("TCS").PageSize(1001).Do(t.Context()); return err }},
			{name: "from_after_to", call: func() error {
				_, err := c.Stocks.TechnicalIndicators("TCS").From("2026-12-08").To("2026-12-01").Do(t.Context())
				return err
			}},
			{name: "invalid_exchange", call: func() error {
				_, err := c.Stocks.TechnicalIndicators("TCS").Exchange("BAD").Do(t.Context())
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

	t.Run("iter_upgrades_page_size_to_1000_and_all", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/TCS/technical-indicators", url.Values{
					"sma_period": {"20"},
					"ema_period": {"20"},
					"rsi_period": {"14"},
					"page":       {"1"},
					"page_size":  {"1000"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-12-07"}],"pagination":{"page":1,"page_size":1000,"total_items":2,"total_pages":2}}`)
			case 2:
				assertRequest(t, r, "/v1/stocks/TCS/technical-indicators", url.Values{
					"sma_period": {"20"},
					"ema_period": {"20"},
					"rsi_period": {"14"},
					"page":       {"2"},
					"page_size":  {"1000"},
				}, true)
				writeJSON(t, w, http.StatusOK, `{"data":[{"trade_date":"2026-12-06"}],"pagination":{"page":2,"page_size":1000,"total_items":2,"total_pages":2}}`)
			}
		})

		items, err := c.Stocks.TechnicalIndicators("TCS").Page(4).PageSize(10).All(t.Context())
		if err != nil {
			t.Fatalf("TechnicalIndicators().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].TradeDate", items[0].TradeDate, "2026-12-07")
		assertEqual(t, "items[1].TradeDate", items[1].TradeDate, "2026-12-06")
	})
}

func TestStocksService_Financials(t *testing.T) {
	t.Parallel()

	t.Run("defaults_pit_params_include_undated_and_decode", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/stocks/HDFCBANK/financials", url.Values{
					"period_type":     {"annual"},
					"page":            {"2"},
					"page_size":       {"100"},
					"exchange":        {"NSE"},
					"as_of":           {"2026-06-30"},
					"include_undated": {"true"},
				}, true)
			case 2:
				assertRequest(t, r, "/v1/stocks/HDFCBANK/financials", url.Values{
					"period_type":     {"quarterly"},
					"page":            {"1"},
					"page_size":       {"20"},
					"include_undated": {"false"},
				}, true)
			case 3:
				// Unset IncludeUndated must omit include_undated from query.
				assertRequest(t, r, "/v1/stocks/HDFCBANK/financials", url.Values{
					"period_type": {"quarterly"},
					"page":        {"1"},
					"page_size":   {"20"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"period_type": "annual",
						"fiscal_year": "FY26",
						"quarter": null,
						"period_end_date": "2026-03-31",
						"revenue": 2850000000000,
						"net_profit": 650000000000,
						"net_profit_attributable_to_owners_derived": false,
						"eps": 85.4,
						"eps_adjusted": 85.4,
						"basis_changed": false,
						"segment_revenue": [
							{"segment": "Retail Banking", "value": 1800000000000},
							{"segment": "Wholesale", "value": null}
						],
						"segment_results_total": 720000000000,
						"filed_period_days": 365,
						"total_assets": 36000000000000,
						"cash_flow_operating": 950000000000,
						"capex": 45000000000,
						"deposits": 23800000000000,
						"gross_npa_pct": 1.24,
						"gross_premium_income": null,
						"consolidation_type": "consolidated",
						"is_audited": true,
						"statement_format": "bank",
						"filed_date": "2026-04-20"
					}
				],
				"pagination": {"page": 1, "page_size": 20, "total_items": 1, "total_pages": 1}
			}`)
		})

		base := c.Stocks.Financials("HDFCBANK")
		got, err := base.
			PeriodType("  ANNUAL ").
			Page(2).
			PageSize(100).
			Exchange("nse").
			AsOf(" 2026-06-30 ").
			IncludeUndated(true).
			Do(t.Context())
		if err != nil {
			t.Fatalf("derived Financials().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 1)
		fp := got.Data[0]
		assertEqual(t, "PeriodType", fp.PeriodType, "annual")
		assertEqual(t, "FiscalYear", fp.FiscalYear, "FY26")
		assertNilPtr(t, "Quarter", fp.Quarter)
		assertEqual(t, "PeriodEndDate", fp.PeriodEndDate, "2026-03-31")
		assertPtrEqual(t, "Revenue", fp.Revenue, 2850000000000.0)
		assertPtrEqual(t, "NetProfit", fp.NetProfit, 650000000000.0)
		assertPtrEqual(t, "EPS", fp.EPS, 85.4)
		assertEqual(t, "len(SegmentRevenue)", len(fp.SegmentRevenue), 2)
		assertEqual(t, "SegmentRevenue[0].Segment", fp.SegmentRevenue[0].Segment, "Retail Banking")
		assertPtrEqual(t, "SegmentRevenue[0].Value", fp.SegmentRevenue[0].Value, 1800000000000.0)
		assertNilPtr(t, "SegmentRevenue[1].Value", fp.SegmentRevenue[1].Value)
		assertPtrEqual(t, "FiledPeriodDays", fp.FiledPeriodDays, 365)
		assertPtrEqual(t, "Deposits", fp.Deposits, 23800000000000.0)
		assertPtrEqual(t, "GrossNPAPct", fp.GrossNPAPct, 1.24)
		assertNilPtr(t, "GrossPremiumIncome", fp.GrossPremiumIncome)
		assertPtrEqual(t, "ConsolidationType", fp.ConsolidationType, "consolidated")
		assertPtrEqual(t, "IsAudited", fp.IsAudited, true)
		assertPtrEqual(t, "StatementFormat", fp.StatementFormat, "bank")
		assertPtrEqual(t, "FiledDate", fp.FiledDate, "2026-04-20")

		if _, err := base.IncludeUndated(false).Do(t.Context()); err != nil {
			t.Fatalf("IncludeUndated(false) Financials().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base Financials().Do() unexpected error: %v", err)
		}
	})

	t.Run("v012_period_label_associates_discontinued_leases_and_insurer_nulls", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/stocks/BHARTIARTL/financials", url.Values{
				"period_type": {"quarterly"},
				"page":        {"1"},
				"page_size":   {"20"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"data": [
					{
						"period_type": "quarterly",
						"fiscal_year": "2026-27",
						"quarter": "Q2",
						"period_label": "H1",
						"period_end_date": "2026-09-30",
						"reported_period_days": 183,
						"share_of_profit_associates": -1104200000,
						"profit_from_discontinued_operations": 0,
						"lease_liabilities_current": 92407000000,
						"lease_liabilities_non_current": 644996000000
					},
					{
						"period_type": "annual",
						"fiscal_year": "2025-26",
						"quarter": null,
						"period_label": null,
						"period_end_date": "2026-03-31",
						"share_of_profit_associates": null,
						"profit_from_discontinued_operations": 150160100000,
						"total_assets": null,
						"total_equity": null,
						"equity_attributable_to_owners": null,
						"minority_interest_balance": null,
						"lease_liabilities_current": null,
						"lease_liabilities_non_current": null,
						"statement_format": "insurer"
					}
				],
				"pagination": {"page": 1, "page_size": 20, "total_items": 2, "total_pages": 1}
			}`)
		})

		got, err := c.Stocks.Financials("BHARTIARTL").Do(t.Context())
		if err != nil {
			t.Fatalf("Financials().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(Data)", len(got.Data), 2)

		h1 := got.Data[0]
		assertPtrEqual(t, "Data[0].Quarter", h1.Quarter, "Q2")
		assertPtrEqual(t, "Data[0].PeriodLabel", h1.PeriodLabel, "H1")
		assertPtrEqual(t, "Data[0].ReportedPeriodDays", h1.ReportedPeriodDays, 183)
		assertPtrEqual(t, "Data[0].ShareOfProfitAssociates", h1.ShareOfProfitAssociates, -1104200000.0)
		assertPtrEqual(t, "Data[0].ProfitFromDiscontinuedOperations", h1.ProfitFromDiscontinuedOperations, 0.0)
		assertPtrEqual(t, "Data[0].LeaseLiabilitiesCurrent", h1.LeaseLiabilitiesCurrent, 92407000000.0)
		assertPtrEqual(t, "Data[0].LeaseLiabilitiesNonCurrent", h1.LeaseLiabilitiesNonCurrent, 644996000000.0)

		insurer := got.Data[1]
		assertNilPtr(t, "Data[1].Quarter", insurer.Quarter)
		assertNilPtr(t, "Data[1].PeriodLabel", insurer.PeriodLabel)
		assertNilPtr(t, "Data[1].ShareOfProfitAssociates", insurer.ShareOfProfitAssociates)
		assertPtrEqual(t, "Data[1].ProfitFromDiscontinuedOperations", insurer.ProfitFromDiscontinuedOperations, 150160100000.0)
		assertNilPtr(t, "Data[1].TotalAssets", insurer.TotalAssets)
		assertNilPtr(t, "Data[1].TotalEquity", insurer.TotalEquity)
		assertNilPtr(t, "Data[1].EquityAttributableToOwners", insurer.EquityAttributableToOwners)
		assertNilPtr(t, "Data[1].MinorityInterestBalance", insurer.MinorityInterestBalance)
		assertNilPtr(t, "Data[1].LeaseLiabilitiesCurrent", insurer.LeaseLiabilitiesCurrent)
		assertNilPtr(t, "Data[1].LeaseLiabilitiesNonCurrent", insurer.LeaseLiabilitiesNonCurrent)
		assertPtrEqual(t, "Data[1].StatementFormat", insurer.StatementFormat, "insurer")
	})

	t.Run("pit_403_forbidden", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusForbidden, `{"detail":"as_of requires Developer plan"}`)
		})

		_, err := c.Stocks.Financials("TCS").AsOf("2025-01-01").Do(t.Context())
		if !errors.Is(err, bharatstock.ErrForbidden) {
			t.Fatalf("Financials().AsOf().Do() err = %v, want ErrForbidden", err)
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
			{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestStocksFinancials{}).Do(t.Context()); return err }},
			{name: "nil_service", call: func() error { _, err := nilSvc.Financials("TCS").Do(t.Context()); return err }},
			{name: "nil_context", call: func() error {
				//lint:ignore SA1012 intentionally testing nil context contract
				_, err := c.Stocks.Financials("TCS").Do(nil)
				return err
			}},
			{name: "empty_ticker", call: func() error { _, err := c.Stocks.Financials("").Do(t.Context()); return err }},
			{name: "invalid_period_type", call: func() error {
				_, err := c.Stocks.Financials("TCS").PeriodType("half-yearly").Do(t.Context())
				return err
			}},
			{name: "page_zero", call: func() error { _, err := c.Stocks.Financials("TCS").Page(0).Do(t.Context()); return err }},
			{name: "page_size_zero", call: func() error { _, err := c.Stocks.Financials("TCS").PageSize(0).Do(t.Context()); return err }},
			{name: "page_size_above_max", call: func() error { _, err := c.Stocks.Financials("TCS").PageSize(101).Do(t.Context()); return err }},
			{name: "invalid_exchange", call: func() error { _, err := c.Stocks.Financials("TCS").Exchange("BAD").Do(t.Context()); return err }},
			{name: "invalid_as_of", call: func() error { _, err := c.Stocks.Financials("TCS").AsOf("2026-06").Do(t.Context()); return err }},
			{name: "empty_as_of", call: func() error { _, err := c.Stocks.Financials("TCS").AsOf("").Do(t.Context()); return err }},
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
			assertRequest(t, r, "/v1/stocks/TCS/financials", url.Values{
				"period_type": {"annual"},
				"page":        {page},
				"page_size":   {"100"},
			}, true)
			if page == "1" {
				writeJSON(t, w, http.StatusOK, `{"data":[{"period_type":"annual","fiscal_year":"FY26","period_end_date":"2026-03-31"}],"pagination":{"page":1,"page_size":100,"total_items":2,"total_pages":2}}`)
				return
			}
			writeJSON(t, w, http.StatusOK, `{"data":[{"period_type":"annual","fiscal_year":"FY25","period_end_date":"2025-03-31"}],"pagination":{"page":2,"page_size":100,"total_items":2,"total_pages":2}}`)
		})

		items, err := c.Stocks.Financials("TCS").PeriodType("annual").Page(3).PageSize(5).All(t.Context())
		if err != nil {
			t.Fatalf("Financials().All() unexpected error: %v", err)
		}
		assertEqual(t, "len(items)", len(items), 2)
		assertEqual(t, "items[0].FiscalYear", items[0].FiscalYear, "FY26")
		assertEqual(t, "items[1].FiscalYear", items[1].FiscalYear, "FY25")
		if !slices.Equal(pages, []string{"1", "2"}) {
			t.Errorf("All() fetched pages = %v, want [1 2]", pages)
		}
	})
}
