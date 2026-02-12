package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/GalaDe/weather-service/internal/domain"
	"golang.org/x/sync/singleflight"
)

type LocationProvider interface {
	RandomLocation(ctx context.Context) (domain.Location, error)
}

type ForecastProvider interface {
	GetForecast(ctx context.Context, lat, lon float64) (domain.Forecast, error)
}

type cacheEntry struct {
	val        domain.WeatherAtLocation
	expiresAt  time.Time
	staleUntil time.Time
}

type WeatherService struct {
	locations LocationProvider
	forecast  ForecastProvider

	ttl         time.Duration
	staleWindow time.Duration

	mu    sync.RWMutex
	cache map[string]cacheEntry

	//mechanism that ensures that if multiple requests ask for the same data at the same time
	//only one of them will actually fetch the data from the external service.
	sf singleflight.Group
}

func NewWeatherService(loc LocationProvider, fc ForecastProvider, ttl, staleWindow time.Duration) *WeatherService {
	return &WeatherService{
		locations:   loc,
		forecast:    fc,
		ttl:         ttl,
		staleWindow: staleWindow,
		cache:       make(map[string]cacheEntry),
	}
}

func (s *WeatherService) GetWeather(ctx context.Context) (domain.WeatherAtLocation, string, error) {
	loc, err := s.locations.RandomLocation(ctx)
	if err != nil {
		return domain.WeatherAtLocation{}, "MISS", fmt.Errorf("random location: %w", err)
	}

	key := cacheKey(loc.Latitude, loc.Longitude)
	if v, ok, state := s.getCached(key); ok {
		return v, state, nil
	}

	res, err, _ := s.sf.Do(key, func() (any, error) {
		if v, ok, _ := s.getCached(key); ok {
			return struct {
				val   domain.WeatherAtLocation
				state string
			}{v, "HIT"}, nil
		}

		fc, err := s.forecast.GetForecast(ctx, loc.Latitude, loc.Longitude)
		if err != nil {
			if v, ok := s.getStale(key); ok {
				return struct {
					val   domain.WeatherAtLocation
					state string
				}{v, "STALE"}, nil
			}
			return nil, fmt.Errorf("forecast: %w", err)
		}

		val := domain.WeatherAtLocation{Location: loc, Forecast: fc}
		s.putCached(key, val)

		return struct {
			val   domain.WeatherAtLocation
			state string
		}{val, "MISS"}, nil
	})
	if err != nil {
		return domain.WeatherAtLocation{}, "MISS", err
	}

	out := res.(struct {
		val   domain.WeatherAtLocation
		state string
	})
	return out.val, out.state, nil
}

func (s *WeatherService) getCached(key string) (domain.WeatherAtLocation, bool, string) {
	now := time.Now()

	s.mu.RLock()
	e, ok := s.cache[key]
	s.mu.RUnlock()
	if !ok {
		return domain.WeatherAtLocation{}, false, ""
	}

	if now.Before(e.expiresAt) {
		return e.val, true, "HIT"
	}
	return domain.WeatherAtLocation{}, false, ""
}

func (s *WeatherService) getStale(key string) (domain.WeatherAtLocation, bool) {
	now := time.Now()

	s.mu.RLock()
	e, ok := s.cache[key]
	s.mu.RUnlock()
	if !ok {
		return domain.WeatherAtLocation{}, false
	}

	if now.Before(e.staleUntil) {
		return e.val, true
	}
	return domain.WeatherAtLocation{}, false
}

func (s *WeatherService) putCached(key string, v domain.WeatherAtLocation) {
	now := time.Now()
	entry := cacheEntry{
		val:        v,
		expiresAt:  now.Add(s.ttl),
		staleUntil: now.Add(s.ttl + s.staleWindow),
	}

	s.mu.Lock()
	s.cache[key] = entry
	s.mu.Unlock()
}

func cacheKey(lat, lon float64) string {
	return fmt.Sprintf("%.5f,%.5f", lat, lon)
}
