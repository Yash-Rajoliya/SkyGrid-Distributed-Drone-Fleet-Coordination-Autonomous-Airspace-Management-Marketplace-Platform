package resolution

import (
	"errors"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

type Proposal struct {
	ID             string
	DroneID        string
	Kind           string
	Target         detection.Point3D
	ValidFrom      time.Time
	ExpiresAt      time.Time
	Reason         string
	RequiresReview bool
}

func ValidateProposal(p Proposal, now time.Time) error {
	if strings.TrimSpace(p.ID) == "" ||
		strings.TrimSpace(p.DroneID) == "" ||
		strings.TrimSpace(p.Kind) == "" {
		return errors.New("proposal ID, drone ID, and kind are required")
	}
	if now.IsZero() {
		return errors.New("current time is required")
	}
	if p.ExpiresAt.IsZero() || !p.ExpiresAt.After(now) {
		return errors.New("proposal is expired")
	}
	if !p.ValidFrom.IsZero() && p.ExpiresAt.Before(p.ValidFrom) {
		return errors.New("proposal expires before it becomes valid")
	}
	return nil
}