package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/GalaDe/weather-service/internal/domain"
)

func TestNWSClient_GetForecast_PointsNon2xx_ReturnsError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/points/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusTooManyRequests)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewNWSClient(srv.URL, "(test, test@example.com)", hc, DefaultRetryConfig())

	_, err := c.GetForecast(context.Background(), 33.0, -111.0)
	require.Error(t, err)
	require.Contains(t, err.Error(), "status")
}

func TestNWSClient_GetForecast_ForecastNon2xx_ReturnsError(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/points/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"properties":{"forecast":"` + srvURLPlaceholder() + `/forecast"}}`))
	})

	var srv *httptest.Server
	mux.HandleFunc("/forecast", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	})

	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/points/") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"properties":{"forecast":"` + srv.URL + `/forecast"}}`))
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewNWSClient(srv.URL, "(test, test@example.com)", hc, DefaultRetryConfig())

	_, err := c.GetForecast(context.Background(), 33.0, -111.0)
	require.Error(t, err)
	require.Contains(t, err.Error(), "status")
}

func TestNWSClient_GetForecast_EmptyPeriods_ReturnsErrorNoPanic(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/points/"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"properties":{"forecast":"` + srv.URL + `/forecast"}}`))
		case r.URL.Path == "/forecast":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"properties":{"periods":[]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewNWSClient(srv.URL, "(test, test@example.com)", hc, DefaultRetryConfig())

	_, err := c.GetForecast(context.Background(), 33.0, -111.0)
	require.Error(t, err)
	require.Contains(t, err.Error(), "period")
}

func srvURLPlaceholder() string { return "http://127.0.0.1" }

var _ = domain.Forecast{}
