package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/email"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/push"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/sms"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/templates"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/webhook"
)

type recordingTransport struct {
	lastTarget  string
	lastSubject string
	lastBody    string
	lastHeaders map[string]string
}

func (r *recordingTransport) SendEmail(_ context.Context, to, subject, body string) (string, error) {
	r.lastTarget = to
	r.lastSubject = subject
	r.lastBody = body
	return "email-1", nil
}

func (r *recordingTransport) SendSMS(_ context.Context, to, body string) (string, error) {
	r.lastTarget = to
	r.lastBody = body
	return "sms-1", nil
}

func (r *recordingTransport) SendPush(_ context.Context, deviceToken, title, body string, _ map[string]string) (string, error) {
	r.lastTarget = deviceToken
	r.lastSubject = title
	r.lastBody = body
	return "push-1", nil
}

func (r *recordingTransport) DeliverWebhook(_ context.Context, targetURL string, headers map[string]string, body []byte) (string, error) {
	r.lastTarget = targetURL
	r.lastHeaders = headers
	r.lastBody = string(body)
	return "wh-1", nil
}

func TestAllNotificationChannelsWithTemplatesAndSigning(t *testing.T) {
	ctx := context.Background()
	eng := templates.NewEngine()
	if err := eng.Register(templates.Template{
		Name:    "mission-alert",
		Subject: "Alert for {{drone_id}}",
		Body:    "Mission {{mission_id}} status: {{status}}",
	}); err != nil {
		t.Fatalf("Register error: %v", err)
	}

	vars := map[string]string{
		"drone_id":   "drone-7",
		"mission_id": "m-42",
		"status":     "rerouted",
	}

	rec := &recordingTransport{}

	emailRes, err := email.NewSender(rec, eng).Send(ctx, email.Message{
		To:           "ops@braisetech.example",
		TemplateName: "mission-alert",
		Vars:         vars,
	})
	if err != nil || !emailRes.Delivered || rec.lastSubject != "Alert for drone-7" {
		t.Fatalf("email send failed: res=%+v subj=%q err=%v", emailRes, rec.lastSubject, err)
	}

	smsRes, err := sms.NewSender(rec, eng).Send(ctx, sms.Message{
		To:           "+91 98765 43210",
		TemplateName: "mission-alert",
		Vars:         vars,
	})
	if err != nil || !smsRes.Delivered || rec.lastTarget != "+919876543210" {
		t.Fatalf("sms send failed: res=%+v to=%q err=%v", smsRes, rec.lastTarget, err)
	}

	pushRes, err := push.NewSender(rec, eng).Send(ctx, push.Message{
		DeviceToken:  "fcm-token-xyz",
		TemplateName: "mission-alert",
		Vars:         vars,
	})
	if err != nil || !pushRes.Delivered || !strings.Contains(rec.lastBody, "rerouted") {
		t.Fatalf("push send failed: res=%+v body=%q err=%v", pushRes, rec.lastBody, err)
	}

	whRes, err := webhook.NewSender(rec, "wh-secret-key").Send(ctx, "https://hooks.braisetech.example/events", webhook.Event{
		EventID:   "evt-900",
		EventType: "telemetry.alert",
		Timestamp: time.Date(2026, 11, 28, 13, 30, 0, 0, time.UTC),
		Payload:   map[string]any{"drone_id": "drone-7"},
	})
	if err != nil || !whRes.Delivered || whRes.Signature == "" || rec.lastHeaders["X-Signature-SHA256"] == "" {
		t.Fatalf("webhook send failed: res=%+v headers=%+v err=%v", whRes, rec.lastHeaders, err)
	}
}