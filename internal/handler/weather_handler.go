package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/GalaDe/weather-service/internal/service"
)

type WeatherHandler struct {
	svc            *service.WeatherService
	requestTimeout time.Duration
}

func NewWeatherHandler(svc *service.WeatherService, requestTimeout time.Duration) *WeatherHandler {
	return &WeatherHandler{
		svc:            svc,
		requestTimeout: requestTimeout,
	}
}

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.requestTimeout)
	defer cancel()

	result, cacheState, err := h.svc.GetWeather(ctx)
	if err != nil {
		log.Printf("error getting weather: %v", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("X-Cache", cacheState)
	w.Header().Set("Content-Type", "application/json")

	resp := map[string]string{
		"message": result.Message(),
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("encode response error: %v", err)
	}
}
