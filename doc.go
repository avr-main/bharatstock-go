// Package bharatstock is an unofficial Go client for the BharatStock API.
// This package is not affiliated with or endorsed by BharatStock.
// The client supports Indian equities on NSE and BSE, NSE indices, mutual fund schemes,
// monthly portfolios, corporate deals and market activity.
//
// # Client Construction and Authentication
//
// Construct a validated [*Client] with [NewClient], an API key and optional [Option] overrides.
// Authenticated requests send the API key in the X-API-Key header.
// Public endpoints ([SystemService.Status], [SystemService.Plans], [SystemService.DataSources] and
// [MutualFundsService.Coverage]) omit X-API-Key even when the client has a key.
//
// To override settings without running option or API key validators, start from [DefaultConfig]
// and call [NewClientWithConfig].
// A zero-value [Client] is not usable.
//
// Functional options configure transport behavior:
//
//   - [WithBaseURL] overrides [DefaultBaseURL].
//   - [WithHTTPClient] supplies a custom [*net/http.Client].
//   - [WithTimeout] sets the per-request HTTP timeout (default 30s).
//   - [WithUserAgent] overrides the User-Agent header.
//   - [WithRetries] sets retry attempts after a retryable failure (default 3).
//   - [WithBackoff] sets initial and maximum retry backoff delays (default 500ms and 30s).
//   - [WithResponseSizeMB] sets the maximum response body size read per request (default 10 MiB).
//
// # Concurrency
//
// A [Client] is safe for concurrent use by multiple goroutines after construction.
// Reuse one [*Client] across the application to share HTTP connection pools.
// Service structs and request builders are also safe for concurrent use by multiple goroutines.
// Do not modify a custom [*net/http.Client] after passing that client to [NewClient] or
// [NewClientWithConfig].
//
// # Services and Endpoints
//
// Access endpoint groups through service fields on [*Client] or root methods:
//
//   - [Client.System] groups platform status, pricing plans and data-source attribution.
//   - [Client.Stocks] groups stock profiles, quotes, prices, financials, ratios, indicators,
//     corporate actions, shareholding, peer comparison, deals and mutual fund holdings.
//   - [Client.MutualFunds] groups AMFI schemes, NAV history, trailing returns, monthly portfolios
//     and holdings coverage.
//   - [Client.Market] groups market movers, price shockers and daily FII/DII flows.
//   - [Client.Deals] groups market-wide bulk deals, block deals and insider trades.
//   - [Client.Indices] groups NSE index listings and historical index levels.
//   - [Client.Screener], [Client.Search] and [Client.Get] support stock screening, fuzzy search
//     and low-level GET requests.
//
// Construct each request builder through a service or client method and send the request with Do.
// Zero-value service structs and request builders are not usable.
//
// Endpoints that accept a ticker also accept an ISIN.
// For tickers shared across NSE and BSE, endpoints default to NSE unless the caller sets
// Exchange("BSE") or passes an ISIN.
// Check struct field comments for monetary units.
// MarketCap is in INR on [StockSummary] and [StockDetail] and in INR crores on [ScreenerResult]
// and [MetricsSnapshot].
//
// # Pagination
//
// Paginated endpoints return [*Page] (page-based) or [*OffsetPage] (offset-based) from Do.
// Each paginated request builder also includes Iter and All:
//
//   - Do fetches one page or offset window.
//   - Iter returns a lazy [iter.Seq2] sequence and defaults to the maximum endpoint page size
//     or limit when unset.
//   - All fetches all matching items from page 1 or offset 0 at the maximum page size or limit.
//
// If a page request fails during All, All discards partial results and returns nil and the error.
// Each fetched page or window counts as one API request against the daily quota.
//
// # Retries and Timeouts
//
// All BharatStock API endpoints use HTTP GET.
// On retryable transport errors and HTTP 5xx responses, [*Client] retries a maximum of 3 times by
// default with exponential backoff and full jitter.
// When an HTTP 5xx response includes Retry-After, [*Client] waits for that delay limited to the
// configured maximum backoff.
// When an HTTP 429 response includes a positive Retry-After delay that is not more than the
// maximum backoff, [*Client] retries after waiting.
// [*Client] does not retry requests with a canceled context or permanent TLS certificate errors.
//
// # Errors
//
// Client-side validation and size-limit failures wrap SDK sentinel errors that match with [errors.Is]:
//
//   - [ErrInvalidConfig] for invalid client configuration.
//   - [ErrInvalidArgument] for invalid request parameters, nil contexts or zero-value builders.
//   - [ErrResponseTooLarge] for 2xx response bodies larger than the configured size limit.
//
// Non-2xx HTTP responses return an [*APIError].
// Inspect response metadata with [errors.As] or [errors.AsType] for [*APIError].
// Match HTTP status categories with [errors.Is] against [ErrBadRequest], [ErrUnauthorized],
// [ErrForbidden], [ErrNotFound], [ErrUnprocessableContent], [ErrTooManyRequests] or [ErrServer].
//
// # Quickstart
//
// Construct one [*Client] and call endpoint builders:
//
//	client, err := bharatstock.NewClient(os.Getenv("BHARATSTOCK_API_KEY"))
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	stock, err := client.Stocks.Get("RELIANCE").Do(ctx)
//	if err != nil {
//		if errors.Is(err, bharatstock.ErrNotFound) {
//			log.Print("stock not found")
//			return
//		}
//		var apiErr *bharatstock.APIError
//		if errors.As(err, &apiErr) {
//			log.Printf("api status %d: %s", apiErr.StatusCode, apiErr.Message)
//			return
//		}
//		log.Fatal(err)
//	}
//	fmt.Println(stock.Symbol, stock.CompanyName)
package bharatstock
