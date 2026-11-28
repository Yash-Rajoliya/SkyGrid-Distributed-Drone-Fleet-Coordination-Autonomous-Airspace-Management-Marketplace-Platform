package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/commands"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/compliance"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/decisions"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/retention"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	decisionTrail := decisions.NewTrail()
	commandTrail := commands.NewTrail()
	complianceTrail := compliance.NewTrail()
	retentionMgr := retention.NewManager(retention.DefaultPolicy())

	log.Printf("audit service initialized (decisions=%T commands=%T compliance=%T retention=%T)",
		decisionTrail, commandTrail, complianceTrail, retentionMgr)

	if addr := os.Getenv("AUDIT_SERVICE_ADDR"); addr != "" {
		log.Printf("audit service configured with endpoint %s", addr)
	}

	_ = time.Second
	<-ctx.Done()
	log.Println("audit service shutting down")
}