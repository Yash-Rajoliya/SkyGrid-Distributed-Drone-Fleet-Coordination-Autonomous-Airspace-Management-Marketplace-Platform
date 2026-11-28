
package validation

import (
	"errors"
	"math"
	"time"
)

type Command struct {
	ID             string
	MissionID      string
	DroneID        string
	RegionID       string
	Sequence       uint64
	FencingToken   uint64
	IdempotencyKey string
	Kind           string
	ExpiresAt      time.Time
	Target         Waypoint
}

type CommandContext struct {
	ExpectedRegion      string
	CurrentFencingToken uint64
	LastAcceptedSequence uint64
	Now                 time.Time
	MaxTTL              time.Duration
}

func ValidateCommand(cmd Command, ctx CommandContext) error {
	if cmd.ID == "" || cmd.MissionID == "" || cmd.DroneID == "" ||
		cmd.RegionID == "" || cmd.Kind == "" || cmd.IdempotencyKey == "" {
		return errors.New("command identity, region, kind, and idempotency key are required")
	}
	if ctx.ExpectedRegion == "" || cmd.RegionID != ctx.ExpectedRegion {
		return errors.New("command region mismatch")
	}
	if cmd.Sequence == 0 || cmd.Sequence <= ctx.LastAcceptedSequence {
		return errors.New("command sequence is stale or invalid")
	}
	if cmd.FencingToken == 0 || cmd.FencingToken != ctx.CurrentFencingToken {
		return errors.New("command fencing token is stale")
	}
	if ctx.Now.IsZero() || cmd.ExpiresAt.IsZero() || !cmd.ExpiresAt.After(ctx.Now) {
		return errors.New("command expired or validation time missing")
	}
	if ctx.MaxTTL <= 0 || cmd.ExpiresAt.Sub(ctx.Now) > ctx.MaxTTL {
		return errors.New("command TTL exceeds configured maximum")
	}
	for _, v := range []float64{cmd.Target.X, cmd.Target.Y, cmd.Target.AltitudeM} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("command target coordinates must be finite")
		}
	}
	if cmd.Target.ETA.IsZero() || cmd.Target.ETA.Before(ctx.Now) {
		return errors.New("command target ETA is invalid")
	}
	return nil
}
