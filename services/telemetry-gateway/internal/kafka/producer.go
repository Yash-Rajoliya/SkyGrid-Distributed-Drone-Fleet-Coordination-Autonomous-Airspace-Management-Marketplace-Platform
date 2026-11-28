package kafka

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrProducerBackpressure = errors.New("kafka producer backpressure active")
	ErrProducerClosed       = errors.New("kafka producer closed")
)

type Message struct {
	Key            string
	IdempotencyKey string
	Topic          string
	Payload        []byte
	Timestamp      time.Time
}

type BrokerClient interface {
	PublishBatch(ctx context.Context, topic string, messages []Message) error
}

type Producer struct {
	client          BrokerClient
	defaultTopic    string
	maxInFlight     int
	acquireTimeout  time.Duration
	now             func() time.Time

	mu              sync.Mutex
	closed          bool
	inFlight        int
	seenIdempotency map[string]time.Time
	idempotencyTTL  time.Duration
}

type ProducerConfig struct {
	DefaultTopic   string
	MaxInFlight    int
	AcquireTimeout time.Duration
	IdempotencyTTL time.Duration
}

func NewProducer(client BrokerClient, cfg ProducerConfig) (*Producer, error) {
	if client == nil {
		return nil, errors.New("broker client is required")
	}
	maxInFlight := cfg.MaxInFlight
	if maxInFlight <= 0 {
		maxInFlight = 16
	}
	acquireTimeout := cfg.AcquireTimeout
	if acquireTimeout <= 0 {
		acquireTimeout = 25 * time.Millisecond
	}
	idemTTL := cfg.IdempotencyTTL
	if idemTTL <= 0 {
		idemTTL = 5 * time.Minute
	}
	topic := strings.TrimSpace(cfg.DefaultTopic)
	if topic == "" {
		topic = "drone.telemetry.events"
	}

	return &Producer{
		client:          client,
		defaultTopic:    topic,
		maxInFlight:     maxInFlight,
		acquireTimeout:  acquireTimeout,
		now:             time.Now,
		seenIdempotency: make(map[string]time.Time),
		idempotencyTTL:  idemTTL,
	}, nil
}

func (p *Producer) PublishBatch(ctx context.Context, topic string, messages []Message) (int, error) {
	if ctx == nil {
		return 0, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(messages) == 0 {
		return 0, nil
	}

	targetTopic := strings.TrimSpace(topic)
	if targetTopic == "" {
		targetTopic = p.defaultTopic
	}

	nowFn := p.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if err := p.acquireSlot(ctx, now); err != nil {
		return 0, err
	}
	defer p.releaseSlot()

	unique := make([]Message, 0, len(messages))
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return 0, ErrProducerClosed
	}
	for k, exp := range p.seenIdempotency {
		if now.After(exp) {
			delete(p.seenIdempotency, k)
		}
	}
	for _, msg := range messages {
		if msg.Topic == "" {
			msg.Topic = targetTopic
		}
		if msg.Timestamp.IsZero() {
			msg.Timestamp = now
		}
		idemKey := strings.TrimSpace(msg.IdempotencyKey)
		if idemKey != "" {
			if exp, exists := p.seenIdempotency[idemKey]; exists && !now.After(exp) {
				continue
			}
		}
		unique = append(unique, msg)
	}
	p.mu.Unlock()

	if len(unique) == 0 {
		return 0, nil
	}

	if err := p.client.PublishBatch(ctx, targetTopic, unique); err != nil {
		return 0, fmt.Errorf("publish batch to kafka: %w", err)
	}

	p.mu.Lock()
	for _, msg := range unique {
		if k := strings.TrimSpace(msg.IdempotencyKey); k != "" {
			p.seenIdempotency[k] = now.Add(p.idempotencyTTL)
		}
	}
	p.mu.Unlock()

	return len(unique), nil
}

func (p *Producer) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
}

func (p *Producer) acquireSlot(ctx context.Context, now time.Time) error {
	deadline := now.Add(p.acquireTimeout)
	for {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return ErrProducerClosed
		}
		if p.inFlight < p.maxInFlight {
			p.inFlight++
			p.mu.Unlock()
			return nil
		}
		p.mu.Unlock()

		if !time.Now().UTC().Before(deadline) {
			return fmt.Errorf("%w: max in-flight batches (%d) reached", ErrProducerBackpressure, p.maxInFlight)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Millisecond):
		}
	}
}

func (p *Producer) releaseSlot() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inFlight > 0 {
		p.inFlight--
	}
}