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

type NWSClient struct {
	baseURL   string
	userAgent string
	hc        *http.Client
	retry     RetryConfig
}

func NewNWSClient(baseURL string, userAgent string, hc *http.Client, retry RetryConfig) *NWSClient {
	return &NWSClient{
		baseURL:   baseURL,
		userAgent: userAgent,
		hc:        hc,
		retry:     retry,
	}
}

type nwsPointsResponse struct {
	Properties struct {
		ForecastURL string `json:"forecast"`
	} `json:"properties"`
}

type nwsForecastResponse struct {
	Properties struct {
		Periods []struct {
			DetailedForecast string `json:"detailedForecast"`
		} `json:"periods"`
	} `json:"properties"`
}

func (c *NWSClient) GetForecast(ctx context.Context, lat, lon float64) (domain.Forecast, error) {
	forecastURL, err := c.getForecastURL(ctx, lat, lon)
	if err != nil {
		return domain.Forecast{}, err
	}
	return c.getForecastText(ctx, forecastURL)
}

func (c *NWSClient) getForecastURL(ctx context.Context, lat, lon float64) (string, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", fmt.Errorf("parse nws base url: %w", err)
	}
	u.Path = path.Join(u.Path, "points", fmt.Sprintf("%.5f,%.5f", lat, lon))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/geo+json")

	resp, err := DoWithRetry(ctx, c.hc, req, c.retry)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out nwsPointsResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decode points response: %w", err)
	}
	if out.Properties.ForecastURL == "" {
		return "", fmt.Errorf("points response missing properties.forecast")
	}
	return out.Properties.ForecastURL, nil
}

func (c *NWSClient) getForecastText(ctx context.Context, forecastURL string) (domain.Forecast, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, forecastURL, nil)
	if err != nil {
		return domain.Forecast{}, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/geo+json")

	resp, err := DoWithRetry(ctx, c.hc, req, c.retry)
	if err != nil {
		return domain.Forecast{}, err
	}
	defer resp.Body.Close()

	var out nwsForecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Forecast{}, fmt.Errorf("decode forecast response: %w", err)
	}
	if len(out.Properties.Periods) == 0 {
		return domain.Forecast{}, fmt.Errorf("forecast response had zero periods")
	}

	first := out.Properties.Periods[0]
	return domain.Forecast{
		DetailedForecast: first.DetailedForecast,
	}, nil
}
