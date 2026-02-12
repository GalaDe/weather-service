package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/GalaDe/weather-service/internal/domain"
	"github.com/GalaDe/weather-service/internal/mocks"
	"github.com/stretchr/testify/mock"
)

func TestGetWeather_CacheHit(t *testing.T) {
	locMock := new(mocks.LocationProvider)
	fcMock := new(mocks.ForecastProvider)

	svc := NewWeatherService(locMock, fcMock, 2*time.Minute, 1*time.Minute)

	loc := domain.Location{Name: "Walls", Latitude: 33.0, Longitude: -111.0}
	fc := domain.Forecast{DetailedForecast: "Sunny"}

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()
	fcMock.On("GetForecast", mock.Anything, loc.Latitude, loc.Longitude).Return(fc, nil).Once()

	got1, state1, err := svc.GetWeather(context.Background())
	require.NoError(t, err)
	require.Equal(t, "MISS", state1)
	require.Equal(t, loc.Name, got1.Location.Name)

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()

	got2, state2, err := svc.GetWeather(context.Background())
	require.NoError(t, err)
	require.Equal(t, "HIT", state2)
	require.Equal(t, got1.Forecast.DetailedForecast, got2.Forecast.DetailedForecast)
}

func TestGetWeather_RandomLocationFails(t *testing.T) {
	locMock := new(mocks.LocationProvider)
	fcMock := new(mocks.ForecastProvider)

	svc := NewWeatherService(locMock, fcMock, 2*time.Minute, 1*time.Minute)

	locMock.On("RandomLocation", mock.Anything).Return(domain.Location{}, context.DeadlineExceeded).Once()

	_, _, err := svc.GetWeather(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "random location")
}

func TestGetWeather_ForecastFails_NoStale(t *testing.T) {
	locMock := new(mocks.LocationProvider)
	fcMock := new(mocks.ForecastProvider)

	svc := NewWeatherService(locMock, fcMock, 2*time.Minute, 1*time.Minute)

	loc := domain.Location{Name: "Walls", Latitude: 33.0, Longitude: -111.0}

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()
	fcMock.On("GetForecast", mock.Anything, loc.Latitude, loc.Longitude).Return(domain.Forecast{}, errors.New("nws down")).Once()

	_, _, err := svc.GetWeather(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "forecast")
}

func TestGetWeather_ForecastFails_UsesStale(t *testing.T) {
	locMock := new(mocks.LocationProvider)
	fcMock := new(mocks.ForecastProvider)

	svc := NewWeatherService(locMock, fcMock, 1*time.Second, 30*time.Second)

	loc := domain.Location{Name: "Walls", Latitude: 33.0, Longitude: -111.0}
	okForecast := domain.Forecast{DetailedForecast: "Sunny"}

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()
	fcMock.On("GetForecast", mock.Anything, loc.Latitude, loc.Longitude).Return(okForecast, nil).Once()

	_, _, err := svc.GetWeather(context.Background())
	require.NoError(t, err)

	time.Sleep(1100 * time.Millisecond)

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()
	fcMock.On("GetForecast", mock.Anything, loc.Latitude, loc.Longitude).Return(domain.Forecast{}, errors.New("nws down")).Once()

	got, state, err := svc.GetWeather(context.Background())
	require.NoError(t, err)
	require.Equal(t, "STALE", state)
	require.Equal(t, "Sunny", got.Forecast.DetailedForecast)
}

func TestGetWeather_CacheHit_DoesNotCallForecastAgain(t *testing.T) {
	locMock := new(mocks.LocationProvider)
	fcMock := new(mocks.ForecastProvider)

	svc := NewWeatherService(locMock, fcMock, 5*time.Minute, 1*time.Minute)

	loc := domain.Location{Name: "Walls", Latitude: 33.0, Longitude: -111.0}
	fc := domain.Forecast{DetailedForecast: "Sunny"}

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()
	fcMock.On("GetForecast", mock.Anything, loc.Latitude, loc.Longitude).Return(fc, nil).Once()

	_, state1, err := svc.GetWeather(context.Background())
	require.NoError(t, err)
	require.Equal(t, "MISS", state1)

	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Once()

	_, state2, err := svc.GetWeather(context.Background())
	require.NoError(t, err)
	require.Equal(t, "HIT", state2)

	locMock.AssertExpectations(t)
	fcMock.AssertExpectations(t)
}

func TestGetWeather_Singleflight_DeduplicatesConcurrentForecastFetch(t *testing.T) {
	locMock := new(mocks.LocationProvider)
	fcMock := new(mocks.ForecastProvider)

	svc := NewWeatherService(locMock, fcMock, 30*time.Second, 10*time.Second)

	loc := domain.Location{Name: "Keller", Latitude: 32.9, Longitude: -97.2}
	fc := domain.Forecast{DetailedForecast: "Sunny"}

	const N = 20
	locMock.On("RandomLocation", mock.Anything).Return(loc, nil).Times(N)
	fcMock.On("GetForecast", mock.Anything, loc.Latitude, loc.Longitude).Return(fc, nil).Once()

	var wg sync.WaitGroup
	wg.Add(N)

	errs := make(chan error, N)
	states := make(chan string, N)

	for i := 0; i < N; i++ {
		go func() {
			defer wg.Done()
			_, state, err := svc.GetWeather(context.Background())
			errs <- err
			states <- state
		}()
	}

	wg.Wait()
	close(errs)
	close(states)

	for err := range errs {
		require.NoError(t, err)
	}

	locMock.AssertExpectations(t)
	fcMock.AssertExpectations(t)
}
