package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type RetryConfig struct {
	MaxRetries     int
	BaseDelay      time.Duration
	MaxDelay       time.Duration
	RetryableCodes map[int]bool
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  200 * time.Millisecond,
		MaxDelay:   2 * time.Second,
		RetryableCodes: map[int]bool{
			http.StatusTooManyRequests:     true, // 429
			http.StatusInternalServerError: true, // 500
			http.StatusBadGateway:          true, // 502
			http.StatusServiceUnavailable:  true, // 503
			http.StatusGatewayTimeout:      true, // 504
		},
	}
}

type HTTPError struct {
	StatusCode int
	URL        string
	Body       string
}

func (e *HTTPError) Error() string {
	body := e.Body
	if len(body) > 200 {
		body = body[:200] + "..."
	}
	return fmt.Sprintf("upstream http error: status=%d url=%s body=%q", e.StatusCode, e.URL, body)
}

func DoWithRetry(ctx context.Context, hc *http.Client, req *http.Request, rc RetryConfig) (*http.Response, error) {
	if hc == nil {
		return nil, errors.New("http client is nil")
	}

	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
		_ = req.Body.Close()
	}

	for attempt := 0; ; attempt++ {
		if bodyBytes != nil {
			req.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))
		}

		resp, err := hc.Do(req.WithContext(ctx))
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		var httpErr *HTTPError
		if err == nil {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			httpErr = &HTTPError{StatusCode: resp.StatusCode, URL: req.URL.String(), Body: string(b)}

			if !rc.RetryableCodes[resp.StatusCode] {
				return nil, httpErr
			}
		}

		if attempt >= rc.MaxRetries {
			if err != nil {
				return nil, fmt.Errorf("upstream request failed after retries: %w", err)
			}
			return nil, httpErr
		}

		delay := backoffDelay(rc, attempt)
		if err == nil && resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if d := parseRetryAfter(ra); d > 0 {
					delay = d
				}
			}
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			if err != nil {
				return nil, ctx.Err()
			}
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func backoffDelay(rc RetryConfig, attempt int) time.Duration {
	pow := 1 << attempt
	delay := time.Duration(pow) * rc.BaseDelay
	jitter := time.Duration(rand.Int63n(int64(rc.BaseDelay) + 1))
	delay += jitter
	if delay > rc.MaxDelay {
		return rc.MaxDelay
	}
	return delay
}

func parseRetryAfter(v string) time.Duration {
	secs, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || secs <= 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}
