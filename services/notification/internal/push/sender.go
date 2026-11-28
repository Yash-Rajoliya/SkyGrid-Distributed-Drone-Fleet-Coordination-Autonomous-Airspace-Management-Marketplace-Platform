package push

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/templates"
)

type Message struct {
	DeviceToken  string
	Title        string
	Body         string
	TemplateName string
	Vars         map[string]string
	Data         map[string]string
}

type DeliveryResult struct {
	MessageID string
	Delivered bool
}

type Transport interface {
	SendPush(ctx context.Context, deviceToken, title, body string, data map[string]string) (string, error)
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
		return DeliveryResult{}, errors.New("push transport is required")
	}

	token := strings.TrimSpace(msg.DeviceToken)
	if token == "" {
		return DeliveryResult{}, errors.New("device token is required")
	}

	title := strings.TrimSpace(msg.Title)
	body := msg.Body

	if strings.TrimSpace(msg.TemplateName) != "" {
		if s.engine == nil {
			return DeliveryResult{}, errors.New("template engine is not configured")
		}
		rendered, err := s.engine.Render(msg.TemplateName, msg.Vars)
		if err != nil {
			return DeliveryResult{}, err
		}
		if title == "" {
			title = rendered.Subject
		}
		if strings.TrimSpace(body) == "" {
			body = rendered.Body
		}
	}

	body = strings.TrimSpace(body)
	if title == "" && body == "" {
		return DeliveryResult{}, errors.New("push title or body is required")
	}

	dataCopy := make(map[string]string, len(msg.Data))
	for k, v := range msg.Data {
		if strings.TrimSpace(k) != "" {
			dataCopy[strings.TrimSpace(k)] = v
		}
	}

	id, err := s.transport.SendPush(ctx, token, title, body, dataCopy)
	if err != nil {
		return DeliveryResult{}, fmt.Errorf("send push: %w", err)
	}
	return DeliveryResult{
		MessageID: id,
		Delivered: true,
	}, nil
}