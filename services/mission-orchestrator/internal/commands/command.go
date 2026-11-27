package commands

import (
	"errors"
	"fmt"
	"time"
)

type Priority uint8

const (
	PriorityNormal Priority = iota
	PriorityAutonomous
	PriorityHuman
	PriorityEmergency
	PrioritySafety
)

type Command struct {
	ID             string
	TenantID       string
	RegionID       string
	MissionID      string
	DroneID        string
	Kind           string
	Payload        []byte
	Sequence       uint64
	Priority       Priority
	IdempotencyKey string
	LeaseToken     uint64
	CreatedAt      time.Time
	ExpiresAt      time.Time
	RequestedBy    string
}

func (c Command) Validate(now time.Time) error {
	if c.ID == "" || c.TenantID == "" || c.RegionID == "" ||
		c.MissionID == "" || c.DroneID == "" || c.Kind == "" ||
		c.IdempotencyKey == "" || c.RequestedBy == "" {
		return errors.New("command required field missing")
	}
	if c.Sequence == 0 || c.LeaseToken == 0 {
		return errors.New("sequence and lease token must be positive")
	}
	if c.CreatedAt.IsZero() || c.ExpiresAt.IsZero() ||
		!c.ExpiresAt.After(c.CreatedAt) {
		return errors.New("invalid command validity interval")
	}
	if !now.Before(c.ExpiresAt) {
		return errors.New("command expired")
	}
	if c.Priority > PrioritySafety {
		return fmt.Errorf("invalid command priority %d", c.Priority)
	}
	return nil
}

// MaySupersede defines queue-level precedence only. The safety authority
// still validates the resulting command and its flight envelope.
func MaySupersede(incoming, queued Command) bool {
	if incoming.MissionID != queued.MissionID {
		return false
	}
	if incoming.Priority != queued.Priority {
		return incoming.Priority > queued.Priority
	}
	return incoming.Sequence > queued.Sequence
}