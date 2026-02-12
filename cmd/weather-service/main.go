package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GalaDe/weather-service/internal/client"
	"github.com/GalaDe/weather-service/internal/config"
	"github.com/GalaDe/weather-service/internal/handler"
	"github.com/GalaDe/weather-service/internal/service"
)

func main() {
	cfg := config.Load()

	httpClient := newHTTPClient(cfg.HTTPTimeout)

	retryCfg := client.DefaultRetryConfig()
	retryCfg.MaxRetries = cfg.MaxRetries

	locationClient := client.NewLocationClient(cfg.LocationBaseURL, httpClient, retryCfg)
	nwsClient := client.NewNWSClient(cfg.NWSBaseURL, cfg.NWSUserAgent, httpClient, retryCfg)

	weatherSvc := service.NewWeatherService(
		locationClient,
		nwsClient,
		cfg.CacheTTL,
		cfg.StaleWindow,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	weatherSvc.StartPrefetch(ctx, cfg.PrefetchInterval)

	weatherHandler := handler.NewWeatherHandler(weatherSvc, cfg.RequestTimeout)

	mux := http.NewServeMux()
	mux.HandleFunc("/", weatherHandler.GetWeather)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	waitForShutdownSignal()
	log.Println("shutdown signal received")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		_ = srv.Close()
	}

	log.Println("server stopped")
}

func waitForShutdownSignal() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}

func newHTTPClient(timeout time.Duration) *http.Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
}
