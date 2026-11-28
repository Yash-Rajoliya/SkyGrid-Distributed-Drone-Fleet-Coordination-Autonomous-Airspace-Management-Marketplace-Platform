package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/email"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/push"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/sms"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/templates"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/notification/internal/webhook"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	tmpl := templates.NewEngine()
	emailSender := email.NewSender(nil, tmpl)
	smsSender := sms.NewSender(nil, tmpl)
	pushSender := push.NewSender(nil, tmpl)
	webhookSender := webhook.NewSender(nil, os.Getenv("NOTIFICATION_WEBHOOK_SECRET"))

	log.Printf("notification service initialized (templates=%T email=%T sms=%T push=%T webhook=%T)",
		tmpl, emailSender, smsSender, pushSender, webhookSender)

	if addr := os.Getenv("NOTIFICATION_SERVICE_ADDR"); addr != "" {
		log.Printf("notification service configured with endpoint %s", addr)
	}

	<-ctx.Done()
	log.Println("notification service shutting down")
}