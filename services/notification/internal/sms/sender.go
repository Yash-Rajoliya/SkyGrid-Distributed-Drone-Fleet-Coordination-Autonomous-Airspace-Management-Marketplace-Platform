package sms

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/templates"
)

const MaxSMSLength = 1600

type Message struct {
	To           string
	Body         string
	TemplateName string
	Vars         map[string]string
}

type DeliveryResult struct {
	MessageID string
	Delivered bool
}

type Transport interface {
	SendSMS(ctx context.Context, to, body string) (string, error)
}

type Sender struct {
	transport Transport
	engine    *templates.Engine
}

func NewSender(transport Transport, engine *templates.Engine) *Sender {
	return &Sender{
		transport: transport,
		engine:    engine,
	}
}

func (s *Sender) Send(ctx context.Context, msg Message) (DeliveryResult, error) {
	if ctx == nil {
		return DeliveryResult{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return DeliveryResult{}, err
	}
	if s == nil || s.transport == nil {
		return DeliveryResult{}, errors.New("sms transport is required")
	}

	to := normalizePhone(msg.To)
	if !isValidPhone(to) {
		return DeliveryResult{}, errors.New("valid phone number is required")
	}

	body := msg.Body
	if strings.TrimSpace(msg.TemplateName) != "" {
		if s.engine == nil {
			return DeliveryResult{}, errors.New("template engine is not configured")
		}
		rendered, err := s.engine.Render(msg.TemplateName, msg.Vars)
		if err != nil {
			return DeliveryResult{}, err
		}
		if strings.TrimSpace(body) == "" {
			body = rendered.Body
		}
	}

	body = strings.TrimSpace(body)
	if body == "" {
		return DeliveryResult{}, errors.New("sms body is required")
	}
	if len([]rune(body)) > MaxSMSLength {
		return DeliveryResult{}, errors.New("sms body exceeds maximum allowed length")
	}

	id, err := s.transport.SendSMS(ctx, to, body)
	if err != nil {
		return DeliveryResult{}, fmt.Errorf("send sms: %w", err)
	}
	return DeliveryResult{
		MessageID: id,
		Delivered: true,
	}, nil
}

func normalizePhone(raw string) string {
	var b strings.Builder
	for i, r := range strings.TrimSpace(raw) {
		if r == '+' && i == 0 && b.Len() == 0 {
			b.WriteRune(r)
		} else if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isValidPhone(p string) bool {
	digits := strings.TrimPrefix(p, "+")
	return len(digits) >= 7 && len(digits) <= 15
}