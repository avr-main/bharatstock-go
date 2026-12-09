package bharatstock

import (
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strings"
	"time"
)

// Allowlists define permitted parameter values and their canonical casing for [validateAllowed].
var (
	allowedExchanges         = []string{"NSE", "BSE"}
	allowedStockStatuses     = []string{"listed", "delisted"}
	allowedFilterOps         = []string{"gt", "lt", "gte", "lte", "eq"}
	allowedSortOrders        = []string{"asc", "desc"}
	allowedCompareSorts      = []string{"market_cap", "pe_ratio", "pb_ratio", "roe", "roce"}
	allowedPeriodTypes       = []string{"quarterly", "annual"}
	allowedBuySell           = []string{"BUY", "SELL"}
	allowedTransactionTypes  = []string{"acquisition", "disposal"}
	allowedMoverCategories   = []string{"gainers", "losers", "active"}
	allowedShockerDirections = []string{"up", "down", "both"}
	allowedActionTypes       = []string{
		"dividend",
		"bonus",
		"preference_bonus",
		"split",
		"rights",
		"buyback",
		"merger",
		"demerger",
		"scheme_of_arrangement",
		"capital_reduction",
		"consolidation",
		"delisting",
		"meeting",
		"resolution_plan",
		"interest_payment",
		"share_reissue",
		"other",
	}

	// allowedMetrics maps each filterable screener metric to whether it is also permitted in sort_by.
	allowedMetrics = map[string]bool{
		"price":                           true,
		"high_52w":                        true,
		"low_52w":                         true,
		"distance_from_52w_high_pct":      false,
		"distance_from_52w_low_pct":       false,
		"avg_volume_30d":                  true,
		"avg_delivery_pct_30d":            true,
		"avg_turnover_30d":                true,
		"price_vs_200dma_pct":             true,
		"price_vs_50dma_pct":              true,
		"return_1w":                       true,
		"return_1m":                       true,
		"return_3m":                       true,
		"return_6m":                       true,
		"return_1y":                       true,
		"return_2y":                       true,
		"return_3y":                       true,
		"return_5y":                       true,
		"volatility_30d":                  true,
		"volatility_365d":                 true,
		"market_cap":                      true,
		"pe_ratio":                        true,
		"pb_ratio":                        true,
		"book_value_per_share":            true,
		"roe":                             true,
		"roce":                            true,
		"dividend_yield":                  true,
		"earnings_yield":                  true,
		"peg_ratio":                       true,
		"ev_to_ebitda":                    true,
		"enterprise_value":                true,
		"price_to_sales":                  true,
		"eps":                             true,
		"diluted_eps":                     false,
		"cash_per_share":                  true,
		"revenue_per_share":               true,
		"operating_margin":                true,
		"net_margin":                      true,
		"ebitda_margin":                   true,
		"ebitda":                          true,
		"revenue_ttm":                     true,
		"net_profit_ttm":                  true,
		"revenue_growth_yoy":              true,
		"profit_growth_yoy":               true,
		"eps_growth_yoy":                  true,
		"revenue_growth_qoq":              true,
		"net_profit_margin_qoq_change":    false,
		"debt_to_equity":                  true,
		"current_ratio":                   true,
		"interest_coverage":               true,
		"total_debt":                      true,
		"working_capital":                 true,
		"asset_turnover":                  true,
		"inventory_turnover":              true,
		"receivables_days":                false,
		"payables_days":                   false,
		"cash_flow_operating":             false,
		"free_cash_flow":                  true,
		"cfo_to_net_profit":               true,
		"tax_rate":                        false,
		"depreciation_to_revenue":         false,
		"promoter_holding":                true,
		"promoter_holding_change_qoq":     false,
		"fii_holding":                     true,
		"dii_holding":                     true,
		"mutual_funds_holding":            true,
		"public_holding":                  false,
		"individuals_holding":             false,
		"fii_holding_change_qoq":          false,
		"dii_holding_change_qoq":          false,
		"mutual_funds_holding_change_qoq": false,
		"total_shares":                    false,
	}
)

// validateQuery trims surrounding whitespace from value and returns the trimmed string.
// If the trimmed value is empty, validateQuery returns an error that wraps [ErrInvalidArgument].
func validateQuery(value, endpoint, field string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("%w: %s %s must not be empty", ErrInvalidArgument, endpoint, field)
	}
	return trimmed, nil
}

// validatePathSegment trims whitespace from value, rejects empty values and relative dot segments ("." and "..")
// and returns the path-escaped segment.
// Invalid values return an error that wraps [ErrInvalidArgument].
func validatePathSegment(value, endpoint, field string) (string, error) {
	trimmed, err := validateQuery(value, endpoint, field)
	if err != nil {
		return "", err
	}
	if trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("%w: %s %s must not be a relative path segment (got %q)", ErrInvalidArgument, endpoint, field, value)
	}
	return url.PathEscape(trimmed), nil
}

// validateLimit verifies that value is between minVal and maxVal inclusive.
// Out-of-range values return an error that wraps [ErrInvalidArgument].
func validateLimit(value, minVal, maxVal int, endpoint, field string) error {
	if value < minVal || value > maxVal {
		return fmt.Errorf("%w: %s %s must be between %d and %d (got %d)", ErrInvalidArgument, endpoint, field, minVal, maxVal, value)
	}
	return nil
}

// validatePage verifies that page is 1 or more.
// If page is less than 1, validatePage returns an error that wraps [ErrInvalidArgument].
func validatePage(page int, endpoint string) error {
	if page < minPage {
		return fmt.Errorf("%w: %s page must not be less than %d (got %d)", ErrInvalidArgument, endpoint, minPage, page)
	}
	return nil
}

// validateOffset verifies that offset is 0 or more.
// If offset is less than 0, validateOffset returns an error that wraps [ErrInvalidArgument].
func validateOffset(offset int, endpoint string) error {
	if offset < minOffset {
		return fmt.Errorf("%w: %s offset must not be less than %d (got %d)", ErrInvalidArgument, endpoint, minOffset, offset)
	}
	return nil
}

// validateAllowed trims whitespace from value and matches it case-insensitively against allowed.
// validateAllowed returns the canonical entry from allowed or an error that wraps [ErrInvalidArgument] if no entry matches.
func validateAllowed(value string, allowed []string, endpoint, field string) (string, error) {
	trimmed := strings.TrimSpace(value)
	for _, option := range allowed {
		if strings.EqualFold(trimmed, option) {
			return option, nil
		}
	}
	return "", fmt.Errorf("%w: %s %s must be one of [%s] (got %q)", ErrInvalidArgument, endpoint, field, strings.Join(allowed, ", "), value)
}

// validateFiniteFloat rejects NaN and infinite values before formatting numeric query parameters.
// If value is NaN or infinite, validateFiniteFloat returns an error that wraps [ErrInvalidArgument].
func validateFiniteFloat(value float64, endpoint, field string) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("%w: %s %s must be a finite number (got %v)", ErrInvalidArgument, endpoint, field, value)
	}
	return nil
}

// validateMonth trims whitespace from value and verifies that it is a valid calendar month in strict YYYY-MM format.
// Empty or malformed values return an error that wraps [ErrInvalidArgument].
func validateMonth(value, endpoint, field string) (string, error) {
	trimmed, err := validateQuery(value, endpoint, field)
	if err != nil {
		return "", err
	}
	parsed, err := time.Parse("2006-01", trimmed)
	// Require exact round-trip formatting to reject non-padded months or extended years.
	if err != nil || len(trimmed) != 7 || parsed.Format("2006-01") != trimmed {
		return "", fmt.Errorf("%w: %s %s must be in YYYY-MM format (got %q)", ErrInvalidArgument, endpoint, field, value)
	}
	return trimmed, nil
}

// validateDate trims whitespace from value and verifies that it is a valid calendar date in strict YYYY-MM-DD format (for example, "2026-08-17").
// Empty or malformed values return an error that wraps [ErrInvalidArgument].
func validateDate(value, endpoint, field string) (string, error) {
	trimmed, err := validateQuery(value, endpoint, field)
	if err != nil {
		return "", err
	}
	parsed, err := time.Parse(time.DateOnly, trimmed)
	// Require exact round-trip formatting to reject non-padded dates or extended years.
	if err != nil || len(trimmed) != len(time.DateOnly) || parsed.Format(time.DateOnly) != trimmed {
		return "", fmt.Errorf("%w: %s %s must be in YYYY-MM-DD format (got %q)", ErrInvalidArgument, endpoint, field, value)
	}
	return trimmed, nil
}

// validateDateRange validates optional from and to calendar dates in strict YYYY-MM-DD format.
// When fromSet and toSet are true, validateDateRange verifies that from is not after to.
// validateDateRange returns trimmed dates for set bounds (empty string when unset) or an error that wraps [ErrInvalidArgument].
func validateDateRange(from string, fromSet bool, to string, toSet bool, endpoint string) (string, string, error) {
	var (
		validFrom string
		validTo   string
	)
	if fromSet {
		var err error
		validFrom, err = validateDate(from, endpoint, "from")
		if err != nil {
			return "", "", err
		}
	}
	if toSet {
		var err error
		validTo, err = validateDate(to, endpoint, "to")
		if err != nil {
			return "", "", err
		}
	}
	// Strict YYYY-MM-DD strings sort chronologically in lexicographical order.
	if fromSet && toSet && validFrom > validTo {
		return "", "", fmt.Errorf("%w: %s from (%s) must not be after to (%s)", ErrInvalidArgument, endpoint, validFrom, validTo)
	}
	return validFrom, validTo, nil
}

// validateScreenerMetric trims and lowercases metric and verifies that it is a supported filter metric.
// Unknown or empty metrics return an error that wraps [ErrInvalidArgument].
func validateScreenerMetric(metric, endpoint string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(metric))
	if normalized == "" {
		return "", fmt.Errorf("%w: %s filter metric must not be empty", ErrInvalidArgument, endpoint)
	}
	if _, ok := allowedMetrics[normalized]; !ok {
		return "", fmt.Errorf("%w: %s unknown filter metric %q (use FilterRaw for undocumented metrics)", ErrInvalidArgument, endpoint, metric)
	}
	return normalized, nil
}

// validateScreenerSortBy trims and lowercases metric and verifies that it is a supported sort_by metric.
// Unknown, empty or filter-only metrics return an error that wraps [ErrInvalidArgument].
func validateScreenerSortBy(metric, endpoint string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(metric))
	if normalized == "" {
		return "", fmt.Errorf("%w: %s sort_by must not be empty", ErrInvalidArgument, endpoint)
	}
	sortable, ok := allowedMetrics[normalized]
	if !ok {
		return "", fmt.Errorf("%w: %s unknown sort_by metric %q (use SortByRaw for undocumented metrics)", ErrInvalidArgument, endpoint, metric)
	}
	if !sortable {
		return "", fmt.Errorf("%w: %s metric %q can be filtered on but is not a supported sort_by metric (use SortByRaw to bypass)", ErrInvalidArgument, endpoint, normalized)
	}
	return normalized, nil
}

// validateOutputPointer verifies that output is a non-nil pointer before decoding JSON.
// If output is nil or not a non-nil pointer, validateOutputPointer returns an error that wraps [ErrInvalidArgument].
func validateOutputPointer(output any, endpoint string) error {
	if output == nil {
		return fmt.Errorf("%w: %s output must be a non-nil pointer", ErrInvalidArgument, endpoint)
	}
	rv := reflect.ValueOf(output)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("%w: %s output must be a non-nil pointer", ErrInvalidArgument, endpoint)
	}
	return nil
}
