package email

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/templates"
)

type Message struct {
	To           string
	Subject      string
	Body         string
	TemplateName string
	Vars         map[string]string
}

type DeliveryResult struct {
	MessageID string
	Delivered bool
}

type Transport interface {
	SendEmail(ctx context.Context, to, subject, body string) (string, error)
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
		return DeliveryResult{}, errors.New("email transport is required")
	}

	to := strings.TrimSpace(msg.To)
	if !isValidEmail(to) {
		return DeliveryResult{}, errors.New("valid recipient email address is required")
	}

	subject := strings.TrimSpace(msg.Subject)
	body := msg.Body

	if strings.TrimSpace(msg.TemplateName) != "" {
		if s.engine == nil {
			return DeliveryResult{}, errors.New("template engine is not configured")
		}
		rendered, err := s.engine.Render(msg.TemplateName, msg.Vars)
		if err != nil {
			return DeliveryResult{}, err
		}
		if subject == "" {
			subject = rendered.Subject
		}
		if strings.TrimSpace(body) == "" {
			body = rendered.Body
		}
	}

	if subject == "" {
		return DeliveryResult{}, errors.New("email subject is required")
	}
	if strings.TrimSpace(body) == "" {
		return DeliveryResult{}, errors.New("email body is required")
	}

	id, err := s.transport.SendEmail(ctx, to, subject, body)
	if err != nil {
		return DeliveryResult{}, fmt.Errorf("send email: %w", err)
	}
	return DeliveryResult{
		MessageID: id,
		Delivered: true,
	}, nil
}

func isValidEmail(addr string) bool {
	if addr == "" || strings.ContainsAny(addr, " \t\r\n") {
		return false
	}
	at := strings.IndexByte(addr, '@')
	if at <= 0 || at >= len(addr)-1 {
		return false
	}
	domain := addr[at+1:]
	return strings.ContainsRune(domain, '.') && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}