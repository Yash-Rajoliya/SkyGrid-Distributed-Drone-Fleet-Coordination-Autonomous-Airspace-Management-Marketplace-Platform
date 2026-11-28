package storage

import (
	"context"
	"errors"
	"sync"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/aggregation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/enrichment"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-processor/internal/state"
)

type MemoryStore struct {
	mu         sync.RWMutex
	events     map[string]enrichment.EnrichedTelemetry
	states     map[string]state.DroneState
	aggregates []aggregation.WindowSummary
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		events: make(map[string]enrichment.EnrichedTelemetry),
		states: make(map[string]state.DroneState),
	}
}

func (m *MemoryStore) SaveEvent(ctx context.Context, ev enrichment.EnrichedTelemetry) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if ev.IdempotencyKey == "" {
		return errors.New("idempotency_key is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[ev.IdempotencyKey] = ev
	return nil
}

func (m *MemoryStore) SaveState(ctx context.Context, st state.DroneState) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if st.TenantID == "" || st.DroneID == "" {
		return errors.New("tenant_id and drone_id are required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.states[st.TenantID+":"+st.DroneID] = st
	return nil
}

func (m *MemoryStore) SaveAggregates(ctx context.Context, summaries []aggregation.WindowSummary) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if len(summaries) == 0 {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.aggregates = append(m.aggregates, summaries...)
	return nil
}

func (m *MemoryStore) EventCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.events)
}

func (m *MemoryStore) AggregateCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.aggregates)
}