package bharatstock

import (
	"errors"
	"math"
	"testing"
)

func TestValidateQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "plain", in: "RELIANCE", want: "RELIANCE"},
		{name: "trimmed", in: "  \tTCS\n ", want: "TCS"},
		{name: "empty", in: "", wantErr: true},
		{name: "whitespace_only", in: " \t\r\n ", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := validateQuery(tc.in, "search", "q")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Fatalf("validateQuery(%q) err = %v, want ErrInvalidArgument", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateQuery(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("validateQuery(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidatePathSegment(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "ticker", in: "RELIANCE", want: "RELIANCE"},
		{name: "trimmed", in: "  INFY  ", want: "INFY"},
		{name: "escapes_space", in: "NIFTY 50", want: "NIFTY%2050"},
		{name: "escapes_slash", in: "A/B", want: "A%2FB"},
		{name: "escapes_specials", in: "M&M#1?x=2%3", want: "M&M%231%3Fx=2%253"},
		{name: "contains_dots_allowed", in: "a..b", want: "a..b"},
		{name: "empty", in: "", wantErr: true},
		{name: "spaces_only", in: "   ", wantErr: true},
		{name: "single_dot", in: ".", wantErr: true},
		{name: "single_dot_padded", in: " . ", wantErr: true},
		{name: "double_dot", in: "..", wantErr: true},
		{name: "double_dot_padded", in: " .. ", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := validatePathSegment(tc.in, "stocks.get", "ticker")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Fatalf("validatePathSegment(%q) err = %v, want ErrInvalidArgument", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validatePathSegment(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("validatePathSegment(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateLimitPageOffset(t *testing.T) {
	t.Parallel()

	t.Run("limit", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name    string
			val     int
			wantErr bool
		}{
			{name: "min", val: 1},
			{name: "mid", val: 25},
			{name: "max", val: 50},
			{name: "below_min", val: 0, wantErr: true},
			{name: "negative", val: -5, wantErr: true},
			{name: "above_max", val: 51, wantErr: true},
		} {
			err := validateLimit(tc.val, 1, 50, "search", "limit")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Errorf("validateLimit(%d, 1, 50) err = %v, want ErrInvalidArgument", tc.val, err)
				}
			} else if err != nil {
				t.Errorf("validateLimit(%d, 1, 50) unexpected error: %v", tc.val, err)
			}
		}
	})

	t.Run("page", func(t *testing.T) {
		t.Parallel()
		if err := validatePage(1, "stocks.list"); err != nil {
			t.Errorf("validatePage(1) unexpected error: %v", err)
		}
		if err := validatePage(0, "stocks.list"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validatePage(0) err = %v, want ErrInvalidArgument", err)
		}
		if err := validatePage(-2, "stocks.list"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validatePage(-2) err = %v, want ErrInvalidArgument", err)
		}
	})

	t.Run("offset", func(t *testing.T) {
		t.Parallel()
		if err := validateOffset(0, "deals.bulk"); err != nil {
			t.Errorf("validateOffset(0) unexpected error: %v", err)
		}
		if err := validateOffset(10, "deals.bulk"); err != nil {
			t.Errorf("validateOffset(10) unexpected error: %v", err)
		}
		if err := validateOffset(-1, "deals.bulk"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validateOffset(-1) err = %v, want ErrInvalidArgument", err)
		}
	})
}

func TestValidateAllowed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		allowed []string
		want    string
		wantErr bool
	}{
		{name: "exact_upper", in: "NSE", allowed: allowedExchanges, want: "NSE"},
		{name: "case_insensitive_trimmed", in: "  bse ", allowed: allowedExchanges, want: "BSE"},
		{name: "canonical_lower", in: "ACQUISITION", allowed: allowedTransactionTypes, want: "acquisition"},
		{name: "stock_status_listed", in: "listed", allowed: allowedStockStatuses, want: "listed"},
		{name: "stock_status_delisted_normalized", in: "  DELISTED ", allowed: allowedStockStatuses, want: "delisted"},
		{name: "stock_status_invalid", in: "active", allowed: allowedStockStatuses, wantErr: true},
		{name: "stock_status_empty", in: "   ", allowed: allowedStockStatuses, wantErr: true},
		{name: "action_type_preference_bonus", in: " PREFERENCE_BONUS ", allowed: allowedActionTypes, want: "preference_bonus"},
		{name: "empty", in: "", allowed: allowedExchanges, wantErr: true},
		{name: "unknown", in: "NASDAQ", allowed: allowedExchanges, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := validateAllowed(tc.in, tc.allowed, "stocks.list", "exchange")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Fatalf("validateAllowed(%q) err = %v, want ErrInvalidArgument", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateAllowed(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("validateAllowed(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateFiniteFloat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		val     float64
		wantErr bool
	}{
		{name: "zero", val: 0},
		{name: "neg_zero", val: math.Copysign(0, -1)},
		{name: "positive", val: 42.5},
		{name: "negative", val: -123.45},
		{name: "max_float", val: math.MaxFloat64},
		{name: "nan", val: math.NaN(), wantErr: true},
		{name: "pos_inf", val: math.Inf(1), wantErr: true},
		{name: "neg_inf", val: math.Inf(-1), wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateFiniteFloat(tc.val, "screener", "value")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Errorf("validateFiniteFloat(%v) err = %v, want ErrInvalidArgument", tc.val, err)
				}
				return
			}
			if err != nil {
				t.Errorf("validateFiniteFloat(%v) unexpected error: %v", tc.val, err)
			}
		})
	}
}

func TestValidateMonth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "valid", in: "2026-08", want: "2026-08"},
		{name: "trimmed", in: " 2026-12 ", want: "2026-12"},
		{name: "empty", in: "", wantErr: true},
		{name: "single_digit_month", in: "2026-8", wantErr: true},
		{name: "month_zero", in: "2026-00", wantErr: true},
		{name: "month_13", in: "2026-13", wantErr: true},
		{name: "full_date", in: "2026-08-01", wantErr: true},
		{name: "two_digit_year", in: "26-08", wantErr: true},
		{name: "no_dash", in: "202608", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := validateMonth(tc.in, "mf.portfolios", "month")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Fatalf("validateMonth(%q) err = %v, want ErrInvalidArgument", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateMonth(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("validateMonth(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateDate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "valid", in: "2026-08-17", want: "2026-08-17"},
		{name: "leap_day", in: "2024-02-29", want: "2024-02-29"},
		{name: "trimmed", in: "  2026-01-01  ", want: "2026-01-01"},
		{name: "empty", in: "", wantErr: true},
		{name: "non_leap_feb_29", in: "2025-02-29", wantErr: true},
		{name: "invalid_day", in: "2026-04-31", wantErr: true},
		{name: "unpadded", in: "2026-8-1", wantErr: true},
		{name: "slash_separator", in: "2026/08/17", wantErr: true},
		{name: "month_only", in: "2026-08", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := validateDate(tc.in, "stocks.prices", "from")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Fatalf("validateDate(%q) err = %v, want ErrInvalidArgument", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateDate(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("validateDate(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateDateRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		from     string
		fromSet  bool
		to       string
		toSet    bool
		wantFrom string
		wantTo   string
		wantErr  bool
	}{
		{name: "neither_set_ignores_values", from: "bad", fromSet: false, to: "bad", toSet: false},
		{name: "from_only_valid", from: " 2026-01-01 ", fromSet: true, wantFrom: "2026-01-01"},
		{name: "to_only_valid", to: " 2026-01-31 ", toSet: true, wantTo: "2026-01-31"},
		{name: "from_before_to", from: "2026-01-01", fromSet: true, to: "2026-01-31", toSet: true, wantFrom: "2026-01-01", wantTo: "2026-01-31"},
		{name: "from_equals_to", from: "2026-01-15", fromSet: true, to: "2026-01-15", toSet: true, wantFrom: "2026-01-15", wantTo: "2026-01-15"},
		{name: "from_after_to", from: "2026-02-01", fromSet: true, to: "2026-01-31", toSet: true, wantErr: true},
		{name: "invalid_from", from: "2026-99-01", fromSet: true, to: "2026-01-31", toSet: true, wantErr: true},
		{name: "invalid_to", from: "2026-01-01", fromSet: true, to: "not-a-date", toSet: true, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotFrom, gotTo, err := validateDateRange(tc.from, tc.fromSet, tc.to, tc.toSet, "stocks.prices")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Fatalf("validateDateRange(%q, %t, %q, %t) err = %v, want ErrInvalidArgument", tc.from, tc.fromSet, tc.to, tc.toSet, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateDateRange(%q, %t, %q, %t) unexpected error: %v", tc.from, tc.fromSet, tc.to, tc.toSet, err)
			}
			if gotFrom != tc.wantFrom || gotTo != tc.wantTo {
				t.Errorf("validateDateRange() = (%q, %q), want (%q, %q)", gotFrom, gotTo, tc.wantFrom, tc.wantTo)
			}
		})
	}
}

func TestValidateScreenerMetrics(t *testing.T) {
	t.Parallel()

	t.Run("all_allowed_metrics_consistency", func(t *testing.T) {
		t.Parallel()
		for metric, sortable := range allowedMetrics {
			got, err := validateScreenerMetric("  "+metric+"  ", "screener")
			if err != nil || got != metric {
				t.Errorf("validateScreenerMetric(%q) = (%q, %v), want (%q, nil)", metric, got, err, metric)
			}
			gotSort, sortErr := validateScreenerSortBy(metric, "screener")
			if sortable {
				if sortErr != nil || gotSort != metric {
					t.Errorf("validateScreenerSortBy(%q) = (%q, %v), want (%q, nil)", metric, gotSort, sortErr, metric)
				}
			} else if !errors.Is(sortErr, ErrInvalidArgument) {
				t.Errorf("validateScreenerSortBy(filter-only %q) err = %v, want ErrInvalidArgument", metric, sortErr)
			}
		}
	})

	t.Run("uppercase_normalization_and_errors", func(t *testing.T) {
		t.Parallel()
		if got, err := validateScreenerMetric("  PE_RATIO ", "screener"); err != nil || got != "pe_ratio" {
			t.Errorf("validateScreenerMetric(PE_RATIO) = (%q, %v), want (pe_ratio, nil)", got, err)
		}
		if got, err := validateScreenerSortBy("  Market_Cap ", "screener"); err != nil || got != "market_cap" {
			t.Errorf("validateScreenerSortBy(Market_Cap) = (%q, %v), want (market_cap, nil)", got, err)
		}
		if _, err := validateScreenerMetric("   ", "screener"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validateScreenerMetric(empty) err = %v, want ErrInvalidArgument", err)
		}
		if _, err := validateScreenerMetric("unknown_metric", "screener"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validateScreenerMetric(unknown) err = %v, want ErrInvalidArgument", err)
		}
		if _, err := validateScreenerSortBy("   ", "screener"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validateScreenerSortBy(empty) err = %v, want ErrInvalidArgument", err)
		}
		if _, err := validateScreenerSortBy("unknown_metric", "screener"); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("validateScreenerSortBy(unknown) err = %v, want ErrInvalidArgument", err)
		}
	})
}

func TestValidateOutputPointer(t *testing.T) {
	t.Parallel()

	var (
		structVal struct{ Name string }
		sliceVal  []int
		mapVal    map[string]int
		anyVal    any
		typedNil  *int
	)

	tests := []struct {
		name    string
		out     any
		wantErr bool
	}{
		{name: "struct_pointer", out: &structVal},
		{name: "slice_pointer", out: &sliceVal},
		{name: "map_pointer", out: &mapVal},
		{name: "any_pointer", out: &anyVal},
		{name: "untyped_nil", out: nil, wantErr: true},
		{name: "typed_nil_pointer", out: typedNil, wantErr: true},
		{name: "struct_value", out: structVal, wantErr: true},
		{name: "int_value", out: 42, wantErr: true},
		{name: "slice_value", out: []int{1}, wantErr: true},
		{name: "map_value", out: map[string]int{"a": 1}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateOutputPointer(tc.out, "get")
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidArgument) {
					t.Errorf("validateOutputPointer(%s) err = %v, want ErrInvalidArgument", tc.name, err)
				}
				return
			}
			if err != nil {
				t.Errorf("validateOutputPointer(%s) unexpected error: %v", tc.name, err)
			}
		})
	}
}
