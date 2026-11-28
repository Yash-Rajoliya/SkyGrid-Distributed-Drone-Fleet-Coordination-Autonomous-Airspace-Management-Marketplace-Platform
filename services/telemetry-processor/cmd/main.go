package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/aggregation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/enrichment"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/normalization"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/state"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/storage"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	normalizer := normalization.NewNormalizer()
	enricher := enrichment.NewEnricher(nil)
	stateStore := state.NewStore()
	aggregator := aggregation.NewAggregator(30 * time.Second)
	repo := storage.NewMemoryStore()

	log.Printf("telemetry-processor initialized (normalizer=%T enricher=%T state=%T aggregator=%T storage=%T)",
		normalizer, enricher, stateStore, aggregator, repo)

	if addr := os.Getenv("TELEMETRY_PROCESSOR_ADDR"); addr != "" {
		log.Printf("telemetry-processor configured with endpoint %s", addr)
	}

	<-ctx.Done()
	log.Println("telemetry-processor shutting down")
}