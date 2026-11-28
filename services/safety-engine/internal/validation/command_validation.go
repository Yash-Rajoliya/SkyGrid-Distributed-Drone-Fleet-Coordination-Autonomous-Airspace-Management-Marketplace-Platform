package validation

import (
	"errors"
	"math"
	"strings"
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
	Priority       int
	ExpiresAt      time.Time
	Target         Waypoint
}

type CommandContext struct {
	ExpectedRegion       string
	CurrentFencingToken  uint64
	LastAcceptedSequence uint64
	Now                  time.Time
	MaxTTL               time.Duration
	ClockSkew            time.Duration
}

func IsEmergencyKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "emergency_land", "emergency_stop", "abort", "return_home", "return_to_home", "safety_hold":
		return true
	default:
		return false
	}
}

func EffectiveCommandPriority(cmd Command) int {
	if IsEmergencyKind(cmd.Kind) {
		if cmd.Priority < 1000 {
			return 1000
		}
	}
	return cmd.Priority
}

func ValidateCommand(cmd Command, ctx CommandContext) error {
	if strings.TrimSpace(cmd.ID) == "" ||
		strings.TrimSpace(cmd.MissionID) == "" ||
		strings.TrimSpace(cmd.DroneID) == "" ||
		strings.TrimSpace(cmd.RegionID) == "" ||
		strings.TrimSpace(cmd.Kind) == "" ||
		strings.TrimSpace(cmd.IdempotencyKey) == "" {
		return errors.New("command identity, region, kind, and idempotency key are required")
	}
	if strings.TrimSpace(ctx.ExpectedRegion) == "" ||
		strings.TrimSpace(cmd.RegionID) != strings.TrimSpace(ctx.ExpectedRegion) {
		return errors.New("command region mismatch")
	}
	if cmd.Sequence == 0 || cmd.Sequence <= ctx.LastAcceptedSequence {
		return errors.New("command sequence is stale or invalid")
	}
	if cmd.FencingToken == 0 || cmd.FencingToken != ctx.CurrentFencingToken {
		return errors.New("command fencing token is stale")
	}
	if ctx.Now.IsZero() || cmd.ExpiresAt.IsZero() {
		return errors.New("command expiration and validation time are required")
	}
	skew := ctx.ClockSkew
	if skew < 0 {
		skew = 0
	}
	if !cmd.ExpiresAt.After(ctx.Now.Add(-skew)) {
		return errors.New("command expired")
	}
	if ctx.MaxTTL <= 0 || cmd.ExpiresAt.Sub(ctx.Now) > ctx.MaxTTL {
		return errors.New("command TTL exceeds configured maximum")
	}
	for _, v := range []float64{cmd.Target.X, cmd.Target.Y, cmd.Target.AltitudeM} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("command target coordinates must be finite")
		}
	}
	if cmd.Target.ETA.IsZero() || cmd.Target.ETA.Before(ctx.Now.Add(-skew)) {
		return errors.New("command target ETA is invalid")
	}
	return nil
}