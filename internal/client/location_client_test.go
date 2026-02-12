package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLocationClient_RandomLocation_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/random", r.URL.Path)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"locations": [
				{"name":"Walls","latitude":33.0,"longitude":-111.0}
			]
		}`))
	})

	srv := httptest.NewServer(handler)
	defer srv.Close()

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewLocationClient(srv.URL, hc, DefaultRetryConfig())

	loc, err := c.RandomLocation(context.Background())
	require.NoError(t, err)
	require.Equal(t, "Walls", loc.Name)
	require.Equal(t, 33.0, loc.Latitude)
	require.Equal(t, -111.0, loc.Longitude)
}

func TestLocationClient_RandomLocation_Non2xx_ReturnsError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	srv := httptest.NewServer(handler)
	defer srv.Close()

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewLocationClient(srv.URL, hc, DefaultRetryConfig())

	_, err := c.RandomLocation(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "status")
}

func TestLocationClient_RandomLocation_EmptyArray_ReturnsError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"locations":[]}`))
	})

	srv := httptest.NewServer(handler)
	defer srv.Close()

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewLocationClient(srv.URL, hc, DefaultRetryConfig())

	_, err := c.RandomLocation(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "zero locations")
}

func TestLocationClient_RandomLocation_InvalidJSON_ReturnsError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`not-json`))
	})

	srv := httptest.NewServer(handler)
	defer srv.Close()

	hc := &http.Client{Timeout: 2 * time.Second}
	c := NewLocationClient(srv.URL, hc, DefaultRetryConfig())

	_, err := c.RandomLocation(context.Background())
	require.Error(t, err)
}
