package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Event struct {
	EventID   string         `json:"event_id"`
	EventType string         `json:"event_type"`
	Timestamp time.Time      `json:"timestamp"`
	Payload   map[string]any `json:"payload,omitempty"`
}

type DeliveryResult struct {
	DeliveryID string
	Delivered  bool
	Signature  string
}

type Transport interface {
	DeliverWebhook(ctx context.Context, targetURL string, headers map[string]string, body []byte) (string, error)
}

type Sender struct {
	transport Transport
	secret    string
}

func NewSender(transport Transport, secret string) *Sender {
	return &Sender{
		transport: transport,
		secret:    strings.TrimSpace(secret),
	}
}

func (s *Sender) Send(ctx context.Context, targetURL string, ev Event) (DeliveryResult, error) {
	if ctx == nil {
		return DeliveryResult{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return DeliveryResult{}, err
	}
	if s == nil || s.transport == nil {
		return DeliveryResult{}, errors.New("webhook transport is required")
	}

	rawURL := strings.TrimSpace(targetURL)
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return DeliveryResult{}, errors.New("valid http or https webhook target URL is required")
	}

	if strings.TrimSpace(ev.EventID) == "" {
		return DeliveryResult{}, errors.New("webhook event_id is required")
	}
	if strings.TrimSpace(ev.EventType) == "" {
		return DeliveryResult{}, errors.New("webhook event_type is required")
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}

	payloadBytes, err := json.Marshal(ev)
	if err != nil {
		return DeliveryResult{}, fmt.Errorf("marshal webhook payload: %w", err)
	}

	headers := map[string]string{
		"Content-Type":   "application/json",
		"X-Event-ID":     strings.TrimSpace(ev.EventID),
		"X-Event-Type":   strings.TrimSpace(ev.EventType),
		"X-Timestamp-UTC": ev.Timestamp.UTC().Format(time.RFC3339),
	}

	var sigHex string
	if s.secret != "" {
		mac := hmac.New(sha256.New, []byte(s.secret))
		_, _ = mac.Write(payloadBytes)
		sigHex = hex.EncodeToString(mac.Sum(nil))
		headers["X-Signature-SHA256"] = "sha256=" + sigHex
	}

	id, err := s.transport.DeliverWebhook(ctx, rawURL, headers, payloadBytes)
	if err != nil {
		return DeliveryResult{}, fmt.Errorf("deliver webhook: %w", err)
	}

	return DeliveryResult{
		DeliveryID: id,
		Delivered:  true,
		Signature:  sigHex,
	}, nil
}