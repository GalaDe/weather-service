# Weather Service

A Go-based HTTP service that fetches a random location and returns its current weather forecast using the National Weather Service (NWS) API.
The service is built with production-quality considerations including caching, retry logic, concurrency safety, and graceful shutdown.

## Features

- Random Location Selection via external API
- Weather Forecasting using NWS API
- Intelligent In-Memory Caching
  - TTL-based caching
  - Stale-while-revalidate support
  - Singleflight deduplication to prevent request stampedes
- Retry Logic with exponential backoff and jitter
- Background Prefetching to keep cache warm
- Graceful Shutdown with context cancellation
- Fully configurable via environment variables
- Concurrency-safe cache (verified with Go race detector)


## Requirements

- Go `1.23.4` or newer

## Build

```bash
make build
```

## Run Locally

```bash
make run
```

Default server runs at: `http://localhost:5001`

## API

### `GET /`

Returns current weather for a random location.

Example Request:

```bash
curl -i http://localhost:5001/
```

Example response:

```bash
HTTP/1.1 200 OK
Content-Type: application/json
X-Cache: MISS

{"message":"The weather in Keller is: Sunny, with a high near 66."}
```

Response headers:

- `X-Cache: MISS` when newly fetched
- `X-Cache: HIT` when returned from fresh cache
- `X-Cache: STALE` when stale cache is returned after refresh failure

Error response:

- `503 Service Unavailable` when weather cannot be resolved


### `GET /health`

Health check endpoint.

Response body:

```text
ok
```

## Configuration

All configuration is via environment variables.

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `5001` | HTTP server port |
| `LOCATION_BASE_URL` | `https://locations.patch3s.dev/api` | Base URL for location API |
| `NWS_BASE_URL` | `https://api.weather.gov` | Base URL for NWS API |
| `NWS_USER_AGENT` | `(weather-service, you@example.com)` | Required User-Agent for NWS requests |
| `HTTP_TIMEOUT_SECONDS` | `5` | Timeout for outbound HTTP client |
| `REQUEST_TIMEOUT_SECONDS` | `12` | Per-request timeout in handler |
| `MAX_RETRIES` | `3` | Max retries for retryable upstream responses/errors |
| `CACHE_TTL_SECONDS` | `120` | Fresh cache lifetime |
| `STALE_WINDOW_SECONDS` | `60` | Additional stale fallback window |
| `PREFETCH_INTERVAL_SECONDS` | `30` | Background prefetch interval (`<=0` disables prefetch) |


## Project Structure

- `cmd/weather-service/main.go`: app wiring, HTTP server, graceful shutdown
- `internal/config`: environment-based configuration
- `internal/client`: location + NWS clients and retry logic
- `internal/domain`: core domain models
- `internal/service`: weather orchestration, cache, prefetch
- `internal/handler`: HTTP handler
- `internal/mocks`: generated test mocks

## Key Components

### LocationClient

Fetches random locations from an external API.

**Handles:**

- HTTP status validation
- JSON decoding
- Empty response handling
- Retry logic

---

### NWSClient

Fetches forecast data from the National Weather Service.

**Implements:**

- Points lookup
- Forecast retrieval
- HTTP status validation
- Retry logic with exponential backoff

---

### WeatherService

Core orchestration layer.

**Responsibilities:**

- Retrieve random location
- Fetch forecast
- Cache results
- Serve stale data when upstream fails
- Deduplicate concurrent requests using `singleflight`

The cache is protected by `sync.RWMutex` to ensure concurrency safety.

---

### WeatherHandler

HTTP endpoint handler that:

- Applies request timeout
- Handles service errors
- Returns JSON response
- Sets `X-Cache` header

---

## Caching Strategy

The service implements:

### TTL Cache

Fresh results served directly from memory.

### Stale-While-Revalidate

If upstream fails but cached data is still within the stale window, stale data is returned instead of failing the request.

### Singleflight Deduplication

Prevents the thundering herd problem when multiple concurrent requests hit the same cache key.

---

## Production Considerations

- The service is stateless and horizontally scalable.
- Each instance maintains its own in-memory cache.
- Upstream failures handled via:
  - Retry with backoff
  - Stale fallback
- Configurable timeouts and retry limits.

Concurrency safety verified using Go race detector:

```bash
go test ./... -race
```

## Development

Run tests:

```bash
make test
```

Other commands:

```bash
make fmt
make tidy
make clean
make mocks
```

## Notes

- NWS requests include `Accept: application/geo+json` and configured `User-Agent`.
- Retry logic handles `429`, `500`, `502`, `503`, and `504`.
- Forecast text uses the first period from NWS forecast response.


## Design Tradeoffs

- In-memory cache keeps implementation simple and fast.
- In distributed deployments, a shared cache (e.g., Redis) could be added.
- Prefetch interval is configurable to balance freshness and load.
- Retry strategy is conservative to protect upstream APIs.
