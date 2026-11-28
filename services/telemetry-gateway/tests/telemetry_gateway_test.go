package tests

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/authentication"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/batching"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/ingestion"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/kafka"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/telemetry-gateway/internal/validation"
)

type stubVerifier struct {
	valid bool
	err   error
}

func (v stubVerifier) Verify(_ context.Context, _, _, _ string, now time.Time) (bool, time.Time, error) {
	return v.valid, now.Add(time.Hour), v.err
}

type stubBroker struct {
	published [][]kafka.Message
	err       error
}

func (b *stubBroker) PublishBatch(_ context.Context, _ string, messages []kafka.Message) error {
	if b.err != nil {
		return b.err
	}
	cp := make([]kafka.Message, len(messages))
	copy(cp, messages)
	b.published = append(b.published, cp)
	return nil
}

func validPayloadJSON(eventID string, ts time.Time) []byte {
	payload, _ := json.Marshal(validation.TelemetryEvent{
		EventID:        eventID,
		IdempotencyKey: eventID,
		TenantID:       "tenant-1",
		DroneID:        "drone-1",
		MissionID:      "mission-1",
		Latitude:       18.5204,
		Longitude:      73.8567,
		AltitudeMeters: 120,
		BatteryPercent: 85,
		Timestamp:      ts,
	})
	return payload
}

func TestMalformedPayloadRejected(t *testing.T) {
	auth := authentication.New(stubVerifier{valid: true})
	broker := &stubBroker{}
	prod, err := kafka.NewProducer(broker, kafka.ProducerConfig{})
	if err != nil {
		t.Fatalf("NewProducer error: %v", err)
	}
	svc, err := ingestion.NewService(auth, prod, ingestion.Config{})
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	cred := authentication.Credentials{
		TenantID: "tenant-1",
		DeviceID: "drone-1",
		Token:    "tok-123",
	}

	_, err = svc.Ingest(context.Background(), ingestion.IngestRequest{
		Credentials: cred,
		RawPayload:  []byte("{not-valid-json"),
	})
	if !errors.Is(err, validation.ErrInvalidPayload) {
		t.Fatalf("expected ErrInvalidPayload for malformed json, got %v", err)
	}
}

func TestBatchBoundaryConditions(t *testing.T) {
	b, err := batching.New[int](2, time.Minute)
	if err != nil {
		t.Fatalf("New batcher error: %v", err)
	}
	now := time.Now().UTC()

	if flushed, _ := b.Add(1, now); len(flushed) != 0 {
		t.Fatalf("expected no flush at size 1, got %v", flushed)
	}
	flushed, _ := b.Add(2, now)
	if len(flushed) != 2 || flushed[0] != 1 || flushed[1] != 2 {
		t.Fatalf("expected exact flush of [1 2] at batch size 2, got %v", flushed)
	}
}

func TestDuplicateEventIdempotency(t *testing.T) {
	now := time.Now().UTC()
	auth := authentication.New(stubVerifier{valid: true})
	broker := &stubBroker{}
	prod, err := kafka.NewProducer(broker, kafka.ProducerConfig{})
	if err != nil {
		t.Fatalf("NewProducer error: %v", err)
	}
	svc, err := ingestion.NewService(auth, prod, ingestion.Config{
		BatchSize: 1,
	})
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	cred := authentication.Credentials{
		TenantID: "tenant-1",
		DeviceID: "drone-1",
		Token:    "tok-123",
	}
	raw := validPayloadJSON("evt-100", now)

	first, err := svc.Ingest(context.Background(), ingestion.IngestRequest{
		Credentials: cred,
		RawPayload:  raw,
	})
	if err != nil || !first.Accepted {
		t.Fatalf("expected first event accepted, res=%+v err=%v", first, err)
	}

	second, err := svc.Ingest(context.Background(), ingestion.IngestRequest{
		Credentials: cred,
		RawPayload:  raw,
	})
	if err != nil {
		t.Fatalf("unexpected error on duplicate event: %v", err)
	}
	if !second.Duplicate || second.Accepted {
		t.Fatalf("expected duplicate event to be flagged without acceptance, got %+v", second)
	}
}

func TestBackpressureWhenQueueFull(t *testing.T) {
	now := time.Now().UTC()
	auth := authentication.New(stubVerifier{valid: true})
	broker := &stubBroker{}
	prod, err := kafka.NewProducer(broker, kafka.ProducerConfig{})
	if err != nil {
		t.Fatalf("NewProducer error: %v", err)
	}
	svc, err := ingestion.NewService(auth, prod, ingestion.Config{
		BatchSize:       10,
		MaxPendingQueue: 1,
	})
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	cred := authentication.Credentials{
		TenantID: "tenant-1",
		DeviceID: "drone-1",
		Token:    "tok-123",
	}

	if _, err := svc.Ingest(context.Background(), ingestion.IngestRequest{
		Credentials: cred,
		RawPayload:  validPayloadJSON("evt-1", now),
	}); err != nil {
		t.Fatalf("first ingest failed: %v", err)
	}

	if _, err := svc.Ingest(context.Background(), ingestion.IngestRequest{
		Credentials: cred,
		RawPayload:  validPayloadJSON("evt-2", now),
	}); !errors.Is(err, ingestion.ErrBackpressure) {
		t.Fatalf("expected ErrBackpressure when queue limit is reached, got %v", err)
	}
}