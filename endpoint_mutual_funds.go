package bharatstock

// MutualFundsService groups mutual fund scheme, NAV, return, portfolio and coverage endpoints.
// A zero-value MutualFundsService is not usable.
// Access MutualFundsService through [Client.MutualFunds].
// MutualFundsService is safe for concurrent use by multiple goroutines.
type MutualFundsService struct {
	client *Client
}

// getClient returns the underlying [*Client] or nil when mfs is nil.
func (mfs *MutualFundsService) getClient() *Client {
	if mfs == nil {
		return nil
	}
	return mfs.client
}

// MFScheme represents one AMFI mutual fund scheme variant (scheme, plan and option) from
// GET /v1/mf/schemes and GET /v1/mf/schemes/{scheme_code}.
// The /v1/mf/schemes endpoints key variants by AMFI scheme_code.
// LatestNAV and LatestNAVDate populate on GET /v1/mf/schemes/{scheme_code} and are nil on
// GET /v1/mf/schemes.
type MFScheme struct {
	SchemeCode      string   `json:"scheme_code"`       // AMFI scheme code
	SchemeName      string   `json:"scheme_name"`       // AMFI scheme name
	AMCName         *string  `json:"amc_name"`          // asset management company name or nil when unavailable
	Category        *string  `json:"category"`          // SEBI scheme category or nil when unavailable
	Plan            *string  `json:"plan"`              // plan type (for example, "Direct" or "Regular") or nil when unavailable
	Option          *string  `json:"option"`            // payout option (for example, "Growth" or "IDCW") or nil when unavailable
	ISINGrowth      *string  `json:"isin_growth"`       // growth or dividend-payout ISIN or nil when unavailable
	ISINDivReinvest *string  `json:"isin_div_reinvest"` // dividend-reinvestment ISIN or nil when unavailable
	LatestNAV       *float64 `json:"latest_nav"`        // latest net asset value in INR per unit, nil on GET /v1/mf/schemes
	LatestNAVDate   *string  `json:"latest_nav_date"`   // date of LatestNAV (YYYY-MM-DD), nil on GET /v1/mf/schemes
}

// MFNAVHistory represents the response envelope from GET /v1/mf/schemes/{scheme_code}/nav.
// Data contains daily [MFNAVPoint] entries ordered most recent date first.
type MFNAVHistory struct {
	SchemeCode string       `json:"scheme_code"` // AMFI scheme code
	SchemeName string       `json:"scheme_name"` // AMFI scheme name
	From       *string      `json:"from"`        // inclusive start date filter (YYYY-MM-DD) or nil when omitted
	To         *string      `json:"to"`          // inclusive end date filter (YYYY-MM-DD) or nil when omitted
	Count      int          `json:"count"`       // number of NAV points returned in Data
	Data       []MFNAVPoint `json:"data"`        // daily NAV points ordered most recent date first
}

// MFNAVPoint represents one trading day of Net Asset Value (NAV) for a mutual fund scheme in
// [MFNAVHistory].
type MFNAVPoint struct {
	Date string   `json:"date"` // NAV date (YYYY-MM-DD)
	NAV  *float64 `json:"nav"`  // net asset value in INR per unit or nil when unavailable
}

// MFSchemeReturns represents trailing returns computed from the stored NAV series of a scheme
// from GET /v1/mf/schemes/{scheme_code}/returns.
// Sub-1-year horizons report point-to-point percentage changes.
// Horizons of 1 year or more report annualized returns (CAGR).
// Horizons without sufficient NAV history map to nil.
type MFSchemeReturns struct {
	SchemeCode    string              `json:"scheme_code"`    // AMFI scheme code
	SchemeName    string              `json:"scheme_name"`    // AMFI scheme name
	AsOf          *string             `json:"as_of"`          // valuation date of the return calculation (YYYY-MM-DD) or nil when unavailable
	LatestNAV     *float64            `json:"latest_nav"`     // latest net asset value in INR per unit or nil when unavailable
	InceptionDate *string             `json:"inception_date"` // earliest stored NAV date (YYYY-MM-DD) or nil when unavailable
	ReturnsPct    map[string]*float64 `json:"returns_pct"`    // trailing returns in percent by horizon (for example, "1m", "3m", "6m", "1y", "3y", "5y", "since_inception")
}

// MFFormerName represents a former name of a renamed mutual fund scheme in [MFPortfolioSummary]
// and [MFPortfolioHoldingsPage].
type MFFormerName struct {
	Name              string  `json:"name"`                // former scheme name
	LastPortfolioDate *string `json:"last_portfolio_date"` // last portfolio disclosure date for Name (YYYY-MM-DD) or nil when unavailable
}

// MFPortfolioSummary represents one mutual fund scheme with monthly portfolio holdings from
// GET /v1/mf/portfolios.
// The /v1/mf/portfolios endpoints key schemes by SchemeName rather than AMFI scheme_code.
type MFPortfolioSummary struct {
	SchemeName   string         `json:"scheme_name"`   // scheme name key for portfolio holding endpoints
	FundHouse    string         `json:"fund_house"`    // asset management company name
	LatestMonth  *string        `json:"latest_month"`  // latest available disclosure month (YYYY-MM) or nil when unavailable
	HoldingCount int            `json:"holding_count"` // number of holdings in the latest disclosed portfolio
	FirstMonth   *string        `json:"first_month"`   // earliest available disclosure month including former names (YYYY-MM) or nil when unavailable
	MonthsHeld   int            `json:"months_held"`   // total number of disclosed portfolio months held
	FormerNames  []MFFormerName `json:"former_names"`  // earlier names used by the scheme
}

// MFPortfolioHoldingsPage represents one page of monthly portfolio holdings from
// GET /v1/mf/portfolios/{scheme_name}/holdings, including scheme rename metadata, disclosure dates,
// expense ratio data, and pagination bounds.
//
// A former scheme name resolves to the current scheme with ResolvedFrom set to the requested name.
// When month targets a period covered by that former name, the API serves that history and sets
// RenamedTo to the current scheme name.
// The API sets RestatedOn only when holdings change after the initial load for that month.
type MFPortfolioHoldingsPage struct {
	SchemeName         string               `json:"scheme_name"`         // resolved scheme name
	ResolvedFrom       *string              `json:"resolved_from"`       // requested former name when resolved to the current scheme, or nil
	RenamedTo          *string              `json:"renamed_to"`          // current scheme name when serving history for a former name, or nil
	FormerNames        []MFFormerName       `json:"former_names"`        // earlier names used by the scheme
	FundHouse          *string              `json:"fund_house"`          // asset management company name, or nil when unavailable
	PortfolioDate      *string              `json:"portfolio_date"`      // portfolio disclosure date (YYYY-MM-DD), or nil when unavailable
	RestatedOn         *string              `json:"restated_on"`         // date of portfolio restatement (YYYY-MM-DD), or nil when not restated
	PublishedAt        *string              `json:"published_at"`        // AMC disclosure publication date (YYYY-MM-DD), or nil when unavailable
	DisclosureDeadline *string              `json:"disclosure_deadline"` // SEBI monthly disclosure deadline (YYYY-MM-DD), or nil when unavailable
	CoveragePct        *float64             `json:"coverage_pct"`        // share of total portfolio AUM covered in percent, or nil when unavailable
	ExpenseRatio       *MFExpenseRatio      `json:"expense_ratio"`       // scheme expense ratio breakdown for the portfolio month, or nil when unavailable
	Data               []MFPortfolioHolding `json:"data"`                // portfolio holdings on the current page
	Pagination         Pagination           `json:"pagination"`          // pagination metadata for the response
}

// MFExpenseRatio represents monthly scheme expense ratios embedded in [MFPortfolioHoldingsPage].
//
// Figures run from June 2018 and update daily.
// Before April 2026, BaseExpenseRatio reflects AMFI Base TER instead of SEBI BER, and Basis identifies
// the reporting regime.
// When a plan disclosure is unavailable, Regular or Direct is nil.
type MFExpenseRatio struct {
	Month   string              `json:"month"`   // portfolio month (YYYY-MM)
	AsOf    string              `json:"as_of"`   // effective disclosure date (YYYY-MM-DD)
	Basis   string              `json:"basis"`   // reporting basis (for example, "ber")
	Regular *MFExpenseRatioPlan `json:"regular"` // regular plan expense ratio breakdown, or nil when unavailable
	Direct  *MFExpenseRatioPlan `json:"direct"`  // direct plan expense ratio breakdown, or nil when unavailable
}

// MFExpenseRatioPlan represents expense ratio components in percent for one plan in [MFExpenseRatio].
//
// When a component is absent for a scheme or reporting basis, the corresponding pointer field is nil.
type MFExpenseRatioPlan struct {
	BaseExpenseRatio  *float64 `json:"base_expense_ratio"`  // base expense ratio (BER or AMFI Base TER) in percent
	BrokerageCost     *float64 `json:"brokerage_cost"`      // brokerage cost component in percent
	TransactionCost   *float64 `json:"transaction_cost"`    // transaction cost component in percent
	StatutoryLevies   *float64 `json:"statutory_levies"`    // statutory levies component in percent
	TotalExpenseRatio *float64 `json:"total_expense_ratio"` // total expense ratio in percent
}

// MFPortfolioHolding represents one instrument position in [MFPortfolioHoldingsPage] from
// GET /v1/mf/portfolios/{scheme_name}/holdings.
// Non-equity and foreign holdings set Symbol to nil and identify the instrument with CompanyName
// and ISIN.
type MFPortfolioHolding struct {
	Symbol         *string  `json:"symbol"`          // exchange ticker symbol or nil for non-equity and foreign holdings
	CompanyName    string   `json:"company_name"`    // issuer or instrument name
	ISIN           *string  `json:"isin"`            // International Securities Identification Number or nil when unavailable
	InstrumentType *string  `json:"instrument_type"` // security classification (for example, equity or debt) or nil when unavailable
	Sector         *string  `json:"sector"`          // sector classification or nil when unavailable
	Industry       *string  `json:"industry"`        // industry classification or nil when unavailable
	Quantity       *float64 `json:"quantity"`        // quantity of shares or units held or nil when unavailable
	MarketValueCr  *float64 `json:"market_value_cr"` // holding market value in INR crores or nil when unavailable
	PctOfAUM       *float64 `json:"pct_of_aum"`      // share of scheme assets under management in percent or nil when unavailable
	QuantityChange *float64 `json:"quantity_change"` // month-over-month quantity change or nil when unavailable
}

// MFCoverageReport represents the public mutual fund holdings coverage report from GET /v1/mf-coverage.
type MFCoverageReport struct {
	HouseCount      int               `json:"house_count"`       // total number of covered asset management companies
	FirstPartyCount int               `json:"first_party_count"` // number of asset management companies ingested from first-party AMC disclosures
	SchemeCount     int               `json:"scheme_count"`      // total number of covered mutual fund schemes
	LatestMonth     *string           `json:"latest_month"`      // latest available disclosure month across all houses (YYYY-MM) or nil when unavailable
	Houses          []MFCoverageHouse `json:"houses"`            // coverage breakdown by asset management company
}

// MFCoverageHouse represents one asset management company (AMC) with ingested monthly portfolio
// holdings in [MFCoverageReport].
type MFCoverageHouse struct {
	FundHouse   string  `json:"fund_house"`   // asset management company name
	LatestMonth *string `json:"latest_month"` // latest available disclosure month for the fund house (YYYY-MM) or nil when unavailable
	SchemeCount int     `json:"scheme_count"` // number of covered schemes for the fund house
	FirstParty  bool    `json:"first_party"`  // true when holdings come from first-party AMC disclosures
}
