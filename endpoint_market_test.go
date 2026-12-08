package bharatstock_test

import (
	"errors"
	"math"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/avr-main/bharatstock-go"
)

func TestMarketService_Movers_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/movers", url.Values{
				"category": {"gainers"},
				"limit":    {"20"},
			}, true)
			writeJSON(t, w, http.StatusOK, `[
				{
					"symbol": "TATAMOTORS",
					"company_name": "Tata Motors Ltd",
					"trade_date": "2026-12-04",
					"close": 945.5,
					"prev_close": 900.0,
					"change_pct": 5.06,
					"volume": 12450000
				},
				{
					"symbol": "ILLIQUID",
					"company_name": "Illiquid Corp",
					"trade_date": "2026-12-04",
					"close": null,
					"prev_close": null,
					"change_pct": null,
					"volume": null
				}
			]`)
		})

		got, err := c.Market.Movers().Do(t.Context())
		if err != nil {
			t.Fatalf("Market.Movers().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(got)", len(got), 2)

		assertEqual(t, "got[0].Symbol", got[0].Symbol, "TATAMOTORS")
		assertEqual(t, "got[0].CompanyName", got[0].CompanyName, "Tata Motors Ltd")
		assertEqual(t, "got[0].TradeDate", got[0].TradeDate, "2026-12-04")
		assertPtrEqual(t, "got[0].Close", got[0].Close, 945.5)
		assertPtrEqual(t, "got[0].PrevClose", got[0].PrevClose, 900.0)
		assertPtrEqual(t, "got[0].ChangePct", got[0].ChangePct, 5.06)
		assertPtrEqual(t, "got[0].Volume", got[0].Volume, int64(12450000))

		assertEqual(t, "got[1].Symbol", got[1].Symbol, "ILLIQUID")
		assertNilPtr(t, "got[1].Close", got[1].Close)
		assertNilPtr(t, "got[1].PrevClose", got[1].PrevClose)
		assertNilPtr(t, "got[1].ChangePct", got[1].ChangePct)
		assertNilPtr(t, "got[1].Volume", got[1].Volume)
	})

	t.Run("categories_canonicalization_and_immutability", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			name    string
			input   string
			wantCat string
			limit   int
			wantLim string
		}{
			{name: "losers_upper", input: "  LOSERS ", wantCat: "losers", limit: 1, wantLim: "1"},
			{name: "active_mixed", input: "Active", wantCat: "active", limit: 100, wantLim: "100"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				var calls atomic.Int32
				c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if calls.Add(1) == 1 {
						assertRequest(t, r, "/v1/movers", url.Values{
							"category": {tc.wantCat},
							"limit":    {tc.wantLim},
						}, true)
					} else {
						assertRequest(t, r, "/v1/movers", url.Values{
							"category": {"gainers"},
							"limit":    {"20"},
						}, true)
					}
					writeJSON(t, w, http.StatusOK, `[]`)
				})

				base := c.Market.Movers()
				if _, err := base.Category(tc.input).Limit(tc.limit).Do(t.Context()); err != nil {
					t.Fatalf("derived Movers().Do() unexpected error: %v", err)
				}
				if _, err := base.Do(t.Context()); err != nil {
					t.Fatalf("base Movers().Do() unexpected error: %v", err)
				}
			})
		}
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusTooManyRequests, `{"detail":"rate limited"}`)
		})

		_, err := c.Market.Movers().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrTooManyRequests) {
			t.Fatalf("Market.Movers().Do() err = %v, want ErrTooManyRequests", err)
		}
	})
}

func TestMarketService_Movers_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.MarketService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMarketMovers{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.Movers().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Market.Movers().Do(nil)
			return err
		}},
		{name: "empty_category", call: func() error { _, err := c.Market.Movers().Category("").Do(t.Context()); return err }},
		{name: "invalid_category", call: func() error { _, err := c.Market.Movers().Category("volume").Do(t.Context()); return err }},
		{name: "limit_zero", call: func() error { _, err := c.Market.Movers().Limit(0).Do(t.Context()); return err }},
		{name: "limit_above_max", call: func() error { _, err := c.Market.Movers().Limit(101).Do(t.Context()); return err }},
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

func TestMarketService_PriceShockers_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/price-shockers", url.Values{
				"min_change_pct": {"5"},
				"direction":      {"both"},
				"limit":          {"50"},
			}, true)
			writeJSON(t, w, http.StatusOK, `[
				{
					"symbol": "SUZLON",
					"company_name": "Suzlon Energy Ltd",
					"trade_date": "2026-12-04",
					"close": 68.4,
					"prev_close": 62.0,
					"change_pct": 10.32,
					"volume": 45000000
				},
				{
					"symbol": "NEWCO",
					"company_name": "NewCo Ltd",
					"trade_date": "2026-12-04",
					"close": null,
					"prev_close": null,
					"change_pct": null,
					"volume": null
				}
			]`)
		})

		got, err := c.Market.PriceShockers().Do(t.Context())
		if err != nil {
			t.Fatalf("Market.PriceShockers().Do() unexpected error: %v", err)
		}
		assertEqual(t, "len(got)", len(got), 2)

		assertEqual(t, "got[0].Symbol", got[0].Symbol, "SUZLON")
		assertEqual(t, "got[0].CompanyName", got[0].CompanyName, "Suzlon Energy Ltd")
		assertEqual(t, "got[0].TradeDate", got[0].TradeDate, "2026-12-04")
		assertPtrEqual(t, "got[0].Close", got[0].Close, 68.4)
		assertPtrEqual(t, "got[0].PrevClose", got[0].PrevClose, 62.0)
		assertPtrEqual(t, "got[0].ChangePct", got[0].ChangePct, 10.32)
		assertPtrEqual(t, "got[0].Volume", got[0].Volume, int64(45000000))

		assertNilPtr(t, "got[1].Close", got[1].Close)
		assertNilPtr(t, "got[1].Volume", got[1].Volume)
	})

	t.Run("explicit_params_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch calls.Add(1) {
			case 1:
				assertRequest(t, r, "/v1/price-shockers", url.Values{
					"min_change_pct": {"12.5"},
					"direction":      {"up"},
					"limit":          {"200"},
				}, true)
			case 2:
				assertRequest(t, r, "/v1/price-shockers", url.Values{
					"min_change_pct": {"100"},
					"direction":      {"down"},
					"limit":          {"1"},
				}, true)
			case 3:
				assertRequest(t, r, "/v1/price-shockers", url.Values{
					"min_change_pct": {"5"},
					"direction":      {"both"},
					"limit":          {"50"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `[]`)
		})

		base := c.Market.PriceShockers()
		if _, err := base.MinChangePct(12.5).Direction("  UP ").Limit(200).Do(t.Context()); err != nil {
			t.Fatalf("first PriceShockers().Do() unexpected error: %v", err)
		}
		if _, err := base.MinChangePct(100.0).Direction("DOWN").Limit(1).Do(t.Context()); err != nil {
			t.Fatalf("second PriceShockers().Do() unexpected error: %v", err)
		}
		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base PriceShockers().Do() unexpected error: %v", err)
		}
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusInternalServerError, `{"detail":"boom"}`)
		})

		_, err := c.Market.PriceShockers().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrServer) {
			t.Fatalf("Market.PriceShockers().Do() err = %v, want ErrServer", err)
		}
	})
}

func TestMarketService_PriceShockers_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.MarketService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMarketPriceShockers{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.PriceShockers().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Market.PriceShockers().Do(nil)
			return err
		}},
		{name: "min_change_pct_zero", call: func() error { _, err := c.Market.PriceShockers().MinChangePct(0).Do(t.Context()); return err }},
		{name: "min_change_pct_neg_zero", call: func() error {
			_, err := c.Market.PriceShockers().MinChangePct(math.Copysign(0, -1)).Do(t.Context())
			return err
		}},
		{name: "min_change_pct_negative", call: func() error { _, err := c.Market.PriceShockers().MinChangePct(-2.5).Do(t.Context()); return err }},
		{name: "min_change_pct_above_max", call: func() error { _, err := c.Market.PriceShockers().MinChangePct(100.01).Do(t.Context()); return err }},
		{name: "min_change_pct_nan", call: func() error { _, err := c.Market.PriceShockers().MinChangePct(math.NaN()).Do(t.Context()); return err }},
		{name: "min_change_pct_pos_inf", call: func() error { _, err := c.Market.PriceShockers().MinChangePct(math.Inf(1)).Do(t.Context()); return err }},
		{name: "min_change_pct_neg_inf", call: func() error {
			_, err := c.Market.PriceShockers().MinChangePct(math.Inf(-1)).Do(t.Context())
			return err
		}},
		{name: "empty_direction", call: func() error { _, err := c.Market.PriceShockers().Direction("").Do(t.Context()); return err }},
		{name: "invalid_direction", call: func() error { _, err := c.Market.PriceShockers().Direction("sideways").Do(t.Context()); return err }},
		{name: "limit_zero", call: func() error { _, err := c.Market.PriceShockers().Limit(0).Do(t.Context()); return err }},
		{name: "limit_above_max", call: func() error { _, err := c.Market.PriceShockers().Limit(201).Do(t.Context()); return err }},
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

func TestMarketService_FIIDII_Do(t *testing.T) {
	t.Parallel()

	t.Run("defaults_and_full_decode", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/market/fii-dii", url.Values{
				"latest": {"false"},
				"limit":  {"30"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{
				"from": "2026-11-05",
				"to": "2026-12-04",
				"count": 2,
				"data": [
					{
						"date": "2026-12-04",
						"fii_buy": 14500.25,
						"fii_sell": 15200.75,
						"fii_net": -700.5,
						"dii_buy": 12800.0,
						"dii_sell": 11500.5,
						"dii_net": 1299.5
					},
					{
						"date": "2026-12-03",
						"fii_buy": null,
						"fii_sell": null,
						"fii_net": null,
						"dii_buy": null,
						"dii_sell": null,
						"dii_net": null
					}
				]
			}`)
		})

		got, err := c.Market.FIIDII().Do(t.Context())
		if err != nil {
			t.Fatalf("Market.FIIDII().Do() unexpected error: %v", err)
		}
		assertPtrEqual(t, "From", got.From, "2026-11-05")
		assertPtrEqual(t, "To", got.To, "2026-12-04")
		assertEqual(t, "Count", got.Count, 2)
		assertEqual(t, "len(Data)", len(got.Data), 2)

		first := got.Data[0]
		assertEqual(t, "Data[0].Date", first.Date, "2026-12-04")
		assertPtrEqual(t, "Data[0].FIIBuy", first.FIIBuy, 14500.25)
		assertPtrEqual(t, "Data[0].FIISell", first.FIISell, 15200.75)
		assertPtrEqual(t, "Data[0].FIINet", first.FIINet, -700.5)
		assertPtrEqual(t, "Data[0].DIIBuy", first.DIIBuy, 12800.0)
		assertPtrEqual(t, "Data[0].DIISell", first.DIISell, 11500.5)
		assertPtrEqual(t, "Data[0].DIINet", first.DIINet, 1299.5)

		second := got.Data[1]
		assertEqual(t, "Data[1].Date", second.Date, "2026-12-03")
		assertNilPtr(t, "Data[1].FIIBuy", second.FIIBuy)
		assertNilPtr(t, "Data[1].FIISell", second.FIISell)
		assertNilPtr(t, "Data[1].FIINet", second.FIINet)
		assertNilPtr(t, "Data[1].DIIBuy", second.DIIBuy)
		assertNilPtr(t, "Data[1].DIISell", second.DIISell)
		assertNilPtr(t, "Data[1].DIINet", second.DIINet)
	})

	t.Run("date_range_and_immutability", func(t *testing.T) {
		t.Parallel()

		var calls atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				assertRequest(t, r, "/v1/market/fii-dii", url.Values{
					"latest": {"false"},
					"limit":  {"365"},
					"from":   {"2026-01-01"},
					"to":     {"2026-12-04"},
				}, true)
			} else {
				assertRequest(t, r, "/v1/market/fii-dii", url.Values{
					"latest": {"false"},
					"limit":  {"30"},
				}, true)
			}
			writeJSON(t, w, http.StatusOK, `{"from":null,"to":null,"count":0,"data":[]}`)
		})

		base := c.Market.FIIDII()
		derived := base.From(" 2026-01-01 ").To(" 2026-12-04 ").Limit(365)

		got, err := derived.Do(t.Context())
		if err != nil {
			t.Fatalf("derived FIIDII().Do() unexpected error: %v", err)
		}
		assertNilPtr(t, "From", got.From)
		assertNilPtr(t, "To", got.To)

		if _, err := base.Do(t.Context()); err != nil {
			t.Fatalf("base FIIDII().Do() unexpected error: %v", err)
		}
	})

	t.Run("latest_true_omits_from_to_and_limit_after_validating", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertRequest(t, r, "/v1/market/fii-dii", url.Values{
				"latest": {"true"},
			}, true)
			writeJSON(t, w, http.StatusOK, `{"from":null,"to":null,"count":1,"data":[{"date":"2026-12-04"}]}`)
		})

		got, err := c.Market.FIIDII().
			From("2026-11-01").
			To("2026-12-04").
			Limit(10).
			Latest(true).
			Do(t.Context())
		if err != nil {
			t.Fatalf("FIIDII().Latest(true).Do() unexpected error: %v", err)
		}
		assertEqual(t, "Count", got.Count, 1)
	})

	t.Run("api_error", func(t *testing.T) {
		t.Parallel()

		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(t, w, http.StatusForbidden, `{"detail":"plan required"}`)
		})

		_, err := c.Market.FIIDII().Do(t.Context())
		if !errors.Is(err, bharatstock.ErrForbidden) {
			t.Fatalf("Market.FIIDII().Do() err = %v, want ErrForbidden", err)
		}
	})
}

func TestMarketService_FIIDII_Validation(t *testing.T) {
	t.Parallel()

	c := newUnreachableClient(t)
	var nilSvc *bharatstock.MarketService

	tests := []struct {
		name string
		call func() error
	}{
		{name: "zero_value_request", call: func() error { _, err := (bharatstock.RequestMarketFIIDII{}).Do(t.Context()); return err }},
		{name: "nil_service", call: func() error { _, err := nilSvc.FIIDII().Do(t.Context()); return err }},
		{name: "nil_context", call: func() error {
			//lint:ignore SA1012 intentionally testing nil context contract
			_, err := c.Market.FIIDII().Do(nil)
			return err
		}},
		{name: "limit_zero", call: func() error { _, err := c.Market.FIIDII().Limit(0).Do(t.Context()); return err }},
		{name: "limit_above_max", call: func() error { _, err := c.Market.FIIDII().Limit(366).Do(t.Context()); return err }},
		{name: "invalid_from", call: func() error { _, err := c.Market.FIIDII().From("2026/01/01").Do(t.Context()); return err }},
		{name: "invalid_to", call: func() error { _, err := c.Market.FIIDII().To("2026-13-01").Do(t.Context()); return err }},
		{name: "from_after_to", call: func() error {
			_, err := c.Market.FIIDII().From("2026-12-05").To("2026-12-04").Do(t.Context())
			return err
		}},
		// Latest(true) must still run local validation on chained inputs before omitting them.
		{name: "latest_true_still_validates_limit", call: func() error {
			_, err := c.Market.FIIDII().Limit(0).Latest(true).Do(t.Context())
			return err
		}},
		{name: "latest_true_still_validates_date_range", call: func() error {
			_, err := c.Market.FIIDII().From("2026-12-05").To("2026-12-04").Latest(true).Do(t.Context())
			return err
		}},
		{name: "latest_true_still_validates_malformed_from", call: func() error {
			_, err := c.Market.FIIDII().From("bad-date").Latest(true).Do(t.Context())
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
