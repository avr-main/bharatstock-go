# bharatstock

An unofficial Go SDK for the [BharatStock API](https://bharatstockapi.com).

> **Note:** This library is an independent, unofficial client. It is not affiliated with or endorsed by BharatStock.

`bharatstock` covers Indian equities on NSE and BSE, NSE indices, AMFI mutual fund schemes, monthly mutual fund portfolios, corporate deals, insider disclosures and market activity. The SDK uses only the Go standard library and has zero third-party dependencies.

## Features

- **34 typed endpoints** across stocks, mutual funds, deals, market activity, indices and system metadata, plus a low-level `Client.Get` builder for new or custom paths.
- **Idiomatic Go design** with `context.Context`, functional options, value-receiver request builders and zero external dependencies.
- **Lazy pagination** with `Do` (single page or offset window), `Iter` (`iter.Seq2` iterator) and `All` (full collection).
- **Resilient HTTP transport** with configurable timeouts, response-size caps, exponential backoff with full jitter and `Retry-After` support.
- **Structured errors** with `*APIError` inspection (`errors.As` and `errors.AsType`) and HTTP and SDK sentinel errors (`errors.Is`).
- **Concurrency safety** across `Client`, service structs and request builders.

## Requirements

- Go 1.26 or later (uses `iter.Seq2`, `math/rand/v2` and `errors.AsType`).
- A BharatStock API key for authenticated endpoints (public endpoints do not require a key).

## Installation

Replace `github.com/avr-main/bharatstock-go` with the repository import path:

```bash
go get github.com/avr-main/bharatstock-go
```

## Quickstart

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/avr-main/bharatstock-go"
)

func main() {
	client, err := bharatstock.NewClient(os.Getenv("BHARATSTOCK_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	stock, err := client.Stocks.Get("RELIANCE").Do(ctx)
	if err != nil {
		if errors.Is(err, bharatstock.ErrNotFound) {
			log.Print("stock not found")
			return
		}
		var apiErr *bharatstock.APIError
		if errors.As(err, &apiErr) {
			log.Printf("api status %d: %s", apiErr.StatusCode, apiErr.Message)
			return
		}
		log.Fatal(err)
	}

	fmt.Printf("%s (%s): %s\n", stock.Symbol, stock.Exchange, stock.CompanyName)
}
```

## Configuration

Construct a validated `*Client` with `NewClient` and functional options:

```go
client, err := bharatstock.NewClient(
	os.Getenv("BHARATSTOCK_API_KEY"),
	bharatstock.WithTimeout(15*time.Second),
	bharatstock.WithRetries(5),
	bharatstock.WithBackoff(250*time.Millisecond, 10*time.Second),
	bharatstock.WithResponseSizeMB(20),
	bharatstock.WithUserAgent("my-app/1.0"),
)
```

| Option                      | Default                      | Allowed Range / Rules                                              |
| --------------------------- | ---------------------------- | ------------------------------------------------------------------ |
| `WithBaseURL(rawURL)`       | `https://bharatstockapi.com` | `http` or `https` URL with host; no credentials, query or fragment |
| `WithHTTPClient(hc)`        | Default `*http.Client`       | Must not be `nil`; do not modify `hc` after passing                |
| `WithTimeout(d)`            | `30s`                        | `100ms` to `5m`                                                    |
| `WithUserAgent(ua)`         | `bharatstock-go/<Version>`   | 1–256 printable ASCII bytes with balanced parentheses              |
| `WithRetries(n)`            | `3`                          | `0` to `10` (`0` disables retries)                                 |
| `WithBackoff(initial, max)` | `500ms`, `30s`               | `50ms` to `5m`; `initial` must not exceed `max`                    |
| `WithResponseSizeMB(mb)`    | `10`                         | `1` to `128` MiB                                                   |

To bypass option and API key validation (for example, when calling only public endpoints), start from `DefaultConfig()` and call `NewClientWithConfig(apiKey, &cfg)`.

## Services and Endpoints

| Service / Root       | Methods               | Endpoints                                  |
| -------------------- | --------------------- | ------------------------------------------ |
| `Client.System`      | `Status`              | `/v1/status` (public)                      |
|                      | `Plans`               | `/v1/plans` (public)                       |
|                      | `DataSources`         | `/v1/data-sources` (public)                |
|                      |                       |                                            |
| `Client.Stocks`      | `List`                | `/v1/stocks`                               |
|                      | `Get`                 | `/v1/stocks/{ticker}`                      |
|                      | `Quotes`              | `/v1/stocks/quotes`                        |
|                      | `Compare`             | `/v1/stocks/compare`                       |
|                      | `Prices`              | `/v1/stocks/{ticker}/prices`               |
|                      | `Financials`          | `/v1/stocks/{ticker}/financials`           |
|                      | `Ratios`              | `/v1/stocks/{ticker}/ratios`               |
|                      | `TechnicalIndicators` | `/v1/stocks/{ticker}/technical-indicators` |
|                      | `CorporateActions`    | `/v1/stocks/{ticker}/corporate-actions`    |
|                      | `Shareholding`        | `/v1/stocks/{ticker}/shareholding`         |
|                      | `MFHoldings`          | `/v1/stocks/{ticker}/mf-holdings`          |
|                      | `BulkDeals`           | `/v1/stocks/{ticker}/bulk-deals`           |
|                      | `BlockDeals`          | `/v1/stocks/{ticker}/block-deals`          |
|                      | `InsiderTrades`       | `/v1/stocks/{ticker}/insider-trades`       |
|                      |                       |                                            |
| `Client.MutualFunds` | `Schemes`             | `/v1/mf/schemes`                           |
|                      | `Scheme`              | `/v1/mf/schemes/{scheme_code}`             |
|                      | `SchemeNAV`           | `/v1/mf/schemes/{scheme_code}/nav`         |
|                      | `SchemeReturns`       | `/v1/mf/schemes/{scheme_code}/returns`     |
|                      | `Portfolios`          | `/v1/mf/portfolios`                        |
|                      | `PortfolioHoldings`   | `/v1/mf/portfolios/{scheme_name}/holdings` |
|                      | `Coverage`            | `/v1/mf-coverage` (public)                 |
|                      |                       |                                            |
| `Client.Market`      | `Movers`              | `/v1/movers`                               |
|                      | `PriceShockers`       | `/v1/price-shockers`                       |
|                      | `FIIDII`              | `/v1/market/fii-dii`                       |
|                      |                       |                                            |
| `Client.Deals`       | `Bulk`                | `/v1/deals/bulk`                           |
|                      | `Block`               | `/v1/deals/block`                          |
|                      | `InsiderTrades`       | `/v1/insider-trades`                       |
|                      |                       |                                            |
| `Client.Indices`     | `List`                | `/v1/indices`                              |
|                      | `Prices`              | `/v1/indices/{name}/prices`                |
|                      |                       |                                            |
| Root `Client`        | `Screener`            | `/v1/screener`                             |
|                      | `Search`              | `/v1/search`                               |
|                      | `Get`                 | `/{path}`                                  |

Public endpoints (`System.Status`, `System.Plans`, `System.DataSources` and `MutualFunds.Coverage`) always omit the `X-API-Key` header.

## Usage Examples

### Stock Screener

```go
page, err := client.Screener().
	FilterLT("pe_ratio", 15).
	FilterGT("roe", 12).
	FilterGT("market_cap", 10000). // INR crores
	SortBy("roe").
	SortOrder("desc").
	PageSize(20).
	Do(ctx)
```

### Pagination with `Iter` and `All`

Paginated builders expose `Do`, `Iter` and `All`:

```go
// Stream items lazily across pages. Iter defaults to the endpoint maximum page size.
for row, err := range client.Stocks.Prices("RELIANCE").From("2026-01-01").Iter(ctx) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(row.TradeDate, row.Close)
}

// Fetch all matching records into one slice.
deals, err := client.Deals.Bulk().BuySell("BUY").All(ctx)
```

> **Note:** Each fetched page or offset window counts as one API request against your daily quota. If any request fails during `All`, `All` discards partial results and returns `nil` and the error.

### Shared Tickers (NSE vs. BSE)

Plain `{ticker}` paths default to NSE when a symbol exists on both exchanges. Disambiguate with `Exchange("BSE")` or pass the globally unique ISIN directly:

```go
bseStock, err := client.Stocks.Get("KALYANI").Exchange("BSE").Do(ctx)
byISIN, err := client.Stocks.Get("INE0N6U01018").Do(ctx)
```

### Low-Level Requests

Use `Client.Get` for endpoints without a typed builder (for example, `/v1/mcp/authorize`):

```go
var auth struct {
	Allowed bool `json:"allowed"`
}
err := client.Get("/v1/mcp/authorize").Do(ctx, &auth)
```

Chain `.WithoutAuth()` on `Client.Get` for unauthenticated endpoints.

## Errors

Local validation and response-size failures wrap SDK sentinel errors:

- `ErrInvalidConfig` — invalid client configuration in `NewClient` or `NewClientWithConfig`.
- `ErrInvalidArgument` — invalid request parameters, `nil` context or zero-value builder.
- `ErrResponseTooLarge` — a `2xx` response body is larger than the configured size limit.

Non-`2xx` HTTP responses return `*APIError`, which matches HTTP sentinel errors with `errors.Is`:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrUnprocessableContent` (422)
- `ErrTooManyRequests` (429)
- `ErrServer` (5xx)

Inspect response details (`StatusCode`, `Message`, `Detail`, `RetryAfter`, `Body`) with `errors.As` or `errors.AsType[*APIError]`.

## Retries and Concurrency

- **Retries:** All BharatStock API endpoints use HTTP `GET`. `Client` retries retryable transport errors and `5xx` responses with exponential backoff and full jitter. For `429` responses, `Client` retries only when `Retry-After` is positive and does not exceed the configured maximum backoff. `Client` does not retry canceled contexts or permanent TLS certificate errors.
- **Concurrency:** Reuse one `*Client` across goroutines to share HTTP connection pools. `Client`, service structs and request builders are safe for concurrent use by multiple goroutines.

## Important API Notes

- **Monetary units:** `MarketCap` is in INR on `StockSummary` and `StockDetail` and in INR crores on `ScreenerResult` and `MetricsSnapshot`. Check struct field comments for exact units on each endpoint.
- **Stale prices:** When `PriceStale` is `true`, `PERatio`, `EarningsYield` and `PEGRatio` are `nil`.
- **Mutual fund identifiers:** `/v1/mf/schemes` endpoints use AMFI `scheme_code`, while `/v1/mf/portfolios` endpoints use the stored `scheme_name` string returned by `Client.MutualFunds.Portfolios()`.
