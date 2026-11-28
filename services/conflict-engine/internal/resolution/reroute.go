
package resolution

import (
	"errors"
	"math"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

type Waypoint struct {
	Position detection.Point3D
	ETA      time.Time
}

func BuildRerouteProposal(id, droneID string, route []Waypoint, now time.Time, ttl time.Duration) (Proposal, error) {
	if id == "" || droneID == "" || len(route) < 2 {
		return Proposal{}, errors.New("reroute requires IDs and at least two waypoints")
	}
	if ttl <= 0 {
		return Proposal{}, errors.New("proposal TTL must be positive")
	}
	for i, w := range route {
		p := w.Position
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsNaN(p.Z) ||
			math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || math.IsInf(p.Z, 0) {
			return Proposal{}, errors.New("waypoint coordinates must be finite")
		}
		if w.ETA.IsZero() || (i > 0 && w.ETA.Before(route[i-1].ETA)) {
			return Proposal{}, errors.New("waypoint ETAs must be present and non-decreasing")
		}
	}
	p := Proposal{
		ID: id,
		DroneID: droneID,
		Kind: "reroute",
		Target: route[len(route)-1].Position,
		ValidFrom: now,
		ExpiresAt: now.Add(ttl),
		Reason: "conflict-resolution-candidate",
		RequiresReview: true,
	}
	return p, nil
}
