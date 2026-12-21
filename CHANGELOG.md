# Changelog

This file records notable user-facing changes to `github.com/avr-main/bharatstock-go`.
This project conforms to [Semantic Versioning](https://semver.org).

## [v0.1.2] - 2026-12-22

### Added

- `FinancialPeriod` exposes `PeriodLabel` (`period_label`), `ShareOfProfitAssociates` (`share_of_profit_associates`), `ProfitFromDiscontinuedOperations` (`profit_from_discontinued_operations`), `LeaseLiabilitiesCurrent` (`lease_liabilities_current`), and `LeaseLiabilitiesNonCurrent` (`lease_liabilities_non_current`) on `GET /v1/stocks/{ticker}/financials`.
- `MFPortfolioHoldingsPage` exposes `ExpenseRatio` (`expense_ratio`) through new `MFExpenseRatio` and `MFExpenseRatioPlan` types on `GET /v1/mf/portfolios/{scheme_name}/holdings`.

### Changed

- `Version` updates from `"0.1.1"` to `"0.1.2"` and sets the default `User-Agent` header to `bharatstock-go/0.1.2`.

## [v0.1.1] - 2026-12-09

### Added

- `RequestStocksList.Status` filters `GET /v1/stocks` by `"listed"` or `"delisted"` status and replaces `active_only` when set.
- `RequestStocksList.TradingOn` filters `GET /v1/stocks` to companies trading on a `YYYY-MM-DD` date (Developer plan or higher).
- `StockSummary` and `StockDetail` expose `LastTradingDate` (`last_trading_date`) and `DelistingDate` (`delisting_date`) for delisted companies.
- `ShareholdingPatternItem` exposes `PromoterPledgedPct` (`promoter_pledged_pct`) and `PromoterEncumberedPct` (`promoter_encumbered_pct`).
- `MFPortfolioSummary` exposes `FirstMonth` (`first_month`) and `MonthsHeld` (`months_held`) on `GET /v1/mf/portfolios`.
- `RequestStocksCorporateActions.ActionType` accepts `"preference_bonus"` on `GET /v1/stocks/{ticker}/corporate-actions`.

### Changed

- `Version` updates from `"0.1.0"` to `"0.1.1"` and sets the default `User-Agent` header to `bharatstock-go/0.1.1`.

## [v0.1.0] - 2026-12-08

### Added

- `Client` (`NewClient` and `NewClientWithConfig`) with functional options (`WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithUserAgent`, `WithRetries`, `WithBackoff` and `WithResponseSizeMB`) and zero third-party dependencies.
- Typed request builders for 34 BharatStock endpoints across `System`, `Stocks`, `MutualFunds`, `Market`, `Deals`, `Indices`, `Screener` and `Search`, plus `Client.Get` for custom paths.
- Page-based (`Page`) and offset-based (`OffsetPage`) pagination with `Do`, lazy `Iter` (`iter.Seq2`) and `All` collection methods.
- Structured `*APIError` inspection (`errors.As` and `errors.AsType`), HTTP and SDK sentinel errors (`errors.Is`), exponential backoff with jitter and `Retry-After` support.
- Package documentation (`doc.go`), `README.md`, MIT `LICENSE`, GitHub Actions test and release workflows and stdlib-only unit tests.

[v0.1.2]: https://github.com/avr-main/bharatstock-go/compare/v0.1.1...v0.1.2
[v0.1.1]: https://github.com/avr-main/bharatstock-go/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/avr-main/bharatstock-go/releases/tag/v0.1.0
