package service

import (
	"context"
	"time"
)

// StartPrefetch periodically refreshes the cache in the background.
// This helps reduce latency during traffic spikes by keeping data warm.
func (s *WeatherService) StartPrefetch(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	t := time.NewTicker(interval)
	go func() {
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_, _, _ = s.GetWeather(ctx)
			}
		}
	}()
}
