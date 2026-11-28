package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/approval"
	signing "github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/command-signing"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/emergency"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/escalation"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/supervisor"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/human-intervention/internal/takeover"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	secret := os.Getenv("INTERVENTION_SIGNING_SECRET")
	if secret == "" {
		secret = "dev-intervention-signing-key"
	}

	takeoverMgr := takeover.NewManager(30 * time.Minute)
	escPolicy := escalation.NewPolicy(escalation.DefaultRules())
	appWorkflow := approval.NewWorkflow(5 * time.Minute)
	emgHandler := emergency.NewHandler()
	cmdSigner := signing.NewSigner(secret)
	sup := supervisor.NewController(takeoverMgr, escPolicy, appWorkflow, emgHandler, cmdSigner)

	log.Printf("human-intervention service initialized (supervisor=%T)", sup)

	if addr := os.Getenv("INTERVENTION_SERVICE_ADDR"); addr != "" {
		log.Printf("human-intervention service configured with endpoint %s", addr)
	}

	<-ctx.Done()
	log.Println("human-intervention service shutting down")
}