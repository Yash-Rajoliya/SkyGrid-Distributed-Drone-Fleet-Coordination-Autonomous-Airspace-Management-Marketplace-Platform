package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/authentication"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/batching"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/kafka"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/validation"
)

var (
	ErrBackpressure = errors.New("telemetry ingestion backpressure")
	ErrDuplicate    = errors.New("duplicate telemetry event")
)

type IngestRequest struct {
	Credentials authentication.Credentials
	RawPayload  []byte
}

type IngestResult struct {
	Accepted  bool
	Duplicate bool
	Flushed   int
}

type Config struct {
	BatchSize         int
	BatchFlushDelay   time.Duration
	MaxPendingQueue   int
	IdempotencyTTL    time.Duration
	Validation        validation.Config
	Topic             string
}

type Service struct {
	auth         *authentication.Authenticator
	producer     *kafka.Producer
	batcher      *batching.Batcher[kafka.Message]
	cfg          Config
	now          func() time.Time

	mu           sync.Mutex
	pending      int
	dedupCache   map[string]time.Time
}

func NewService(
	auth *authentication.Authenticator,
	producer *kafka.Producer,
	cfg Config,
) (*Service, error) {
	if auth == nil {
		return nil, errors.New("authenticator is required")
	}
	if producer == nil {
		return nil, errors.New("kafka producer is required")
	}

	batchSize := cfg.BatchSize
	if batchSize <= 0 {
		batchSize = 50
	}
	flushDelay := cfg.BatchFlushDelay
	if flushDelay <= 0 {
		flushDelay = 100 * time.Millisecond
	}
	maxPending := cfg.MaxPendingQueue
	if maxPending <= 0 {
		maxPending = 1024
	}
	idemTTL := cfg.IdempotencyTTL
	if idemTTL <= 0 {
		idemTTL = 5 * time.Minute
	}
	valCfg := cfg.Validation
	if valCfg.MaxClockSkew <= 0 && valCfg.MaxEventAge <= 0 {
		valCfg = validation.DefaultConfig()
	}

	b, err := batching.New[kafka.Message](batchSize, flushDelay)
	if err != nil {
		return nil, err
	}

	cfg.BatchSize = batchSize
	cfg.BatchFlushDelay = flushDelay
	cfg.MaxPendingQueue = maxPending
	cfg.IdempotencyTTL = idemTTL
	cfg.Validation = valCfg

	return &Service{
		auth:       auth,
		producer:   producer,
		batcher:    b,
		cfg:        cfg,
		now:        time.Now,
		dedupCache: make(map[string]time.Time),
	}, nil
}

func (s *Service) Ingest(ctx context.Context, req IngestRequest) (IngestResult, error) {
	if ctx == nil {
		return IngestResult{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return IngestResult{}, err
	}
	if len(req.RawPayload) == 0 {
		return IngestResult{}, fmt.Errorf("%w: empty payload", validation.ErrInvalidPayload)
	}

	if err := s.auth.Authenticate(ctx, req.Credentials); err != nil {
		return IngestResult{}, err
	}

	var ev validation.TelemetryEvent
	if err := json.Unmarshal(req.RawPayload, &ev); err != nil {
		return IngestResult{}, fmt.Errorf("%w: invalid json: %v", validation.ErrInvalidPayload, err)
	}
	if ev.TenantID == "" {
		ev.TenantID = req.Credentials.TenantID
	}
	if ev.DroneID == "" {
		ev.DroneID = req.Credentials.DeviceID
	}

	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if err := validation.ValidateEvent(ev, now, s.cfg.Validation); err != nil {
		return IngestResult{}, err
	}

	s.mu.Lock()
	for k, exp := range s.dedupCache {
		if now.After(exp) {
			delete(s.dedupCache, k)
		}
	}
	if s.pending >= s.cfg.MaxPendingQueue {
		s.mu.Unlock()
		return IngestResult{}, fmt.Errorf("%w: queue depth %d reached limit %d", ErrBackpressure, s.pending, s.cfg.MaxPendingQueue)
	}

	idemKey := validation.EffectiveIdempotencyKey(ev)
	if exp, exists := s.dedupCache[idemKey]; exists && !now.After(exp) {
		s.mu.Unlock()
		return IngestResult{Accepted: false, Duplicate: true}, nil
	}

	s.pending++
	s.dedupCache[idemKey] = now.Add(s.cfg.IdempotencyTTL)
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		if s.pending > 0 {
			s.pending--
		}
		s.mu.Unlock()
	}()

	msg := kafka.Message{
		Key:            ev.DroneID,
		IdempotencyKey: idemKey,
		Topic:          s.cfg.Topic,
		Payload:        append([]byte(nil), req.RawPayload...),
		Timestamp:      ev.Timestamp.UTC(),
	}

	ready, _ := s.batcher.Add(msg, now)
	flushed := 0
	if len(ready) > 0 {
		published, err := s.producer.PublishBatch(ctx, s.cfg.Topic, ready)
		if err != nil {
			s.mu.Lock()
			delete(s.dedupCache, idemKey)
			s.mu.Unlock()
			if errors.Is(err, kafka.ErrProducerBackpressure) {
				return IngestResult{}, fmt.Errorf("%w: %v", ErrBackpressure, err)
			}
			return IngestResult{}, err
		}
		flushed = published
	}

	return IngestResult{
		Accepted:  true,
		Duplicate: false,
		Flushed:   flushed,
	}, nil
}

func (s *Service) Flush(ctx context.Context) (int, error) {
	if ctx == nil {
		return 0, errors.New("context must not be nil")
	}
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	batch := s.batcher.Flush(nowFn().UTC())
	if len(batch) == 0 {
		return 0, nil
	}
	return s.producer.PublishBatch(ctx, s.cfg.Topic, batch)
}