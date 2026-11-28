package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/alerts"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/forecasting"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/normalization"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/weather-adapter/internal/providers"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	prov := providers.NewStaticProvider()
	norm := normalization.NewNormalizer()
	fc := forecasting.NewForecaster()
	ap := alerts.NewProcessor(alerts.DefaultThresholds(), 2*time.Minute)

	log.Printf("weather-adapter initialized (provider=%T normalizer=%T forecaster=%T alerts=%T)",
		prov, norm, fc, ap)

	if addr := os.Getenv("WEATHER_ADAPTER_ADDR"); addr != "" {
		log.Printf("weather-adapter configured with endpoint %s", addr)
	}

	<-ctx.Done()
	log.Println("weather-adapter shutting down")
}