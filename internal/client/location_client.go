package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"

	"github.com/GalaDe/weather-service/internal/domain"
)

type LocationClient struct {
	baseURL string
	hc      *http.Client
	retry   RetryConfig
}

func NewLocationClient(baseURL string, hc *http.Client, retry RetryConfig) *LocationClient {
	return &LocationClient{
		baseURL: baseURL,
		hc:      hc,
		retry:   retry,
	}
}

type locationAPIResponse struct {
	Locations []domain.Location `json:"locations"`
}

func (c *LocationClient) RandomLocation(ctx context.Context) (domain.Location, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return domain.Location{}, fmt.Errorf("parse location base url: %w", err)
	}

	u.Path = path.Join(u.Path, "random")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return domain.Location{}, fmt.Errorf("new request: %w", err)
	}

	resp, err := DoWithRetry(ctx, c.hc, req, c.retry)
	if err != nil {
		return domain.Location{}, err
	}
	defer resp.Body.Close()

	var out locationAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Location{}, fmt.Errorf("decode location response: %w", err)
	}
	if len(out.Locations) == 0 {
		return domain.Location{}, fmt.Errorf("location response had zero locations")
	}
	return out.Locations[0], nil
}
