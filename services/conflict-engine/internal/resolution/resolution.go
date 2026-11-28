
package resolution

import (
	"errors"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

type Proposal struct {
	ID             string
	DroneID        string
	Kind           string
	Target          detection.Point3D
	ValidFrom      time.Time
	ExpiresAt      time.Time
	Reason         string
	RequiresReview bool
}

func ValidateProposal(p Proposal, now time.Time) error {
	if p.ID == "" || p.DroneID == "" || p.Kind == "" {
		return errors.New("proposal ID, drone ID, and kind are required")
	}
	if p.ExpiresAt.IsZero() || !p.ExpiresAt.After(now) {
		return errors.New("proposal is expired")
	}
	if !p.ValidFrom.IsZero() && p.ExpiresAt.Before(p.ValidFrom) {
		return errors.New("proposal expires before it becomes valid")
	}
	return nil
}
