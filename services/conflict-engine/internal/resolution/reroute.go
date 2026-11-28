package resolution

import (
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

const DefaultMaxReroutesPerDrone = 3

var ErrRerouteLoopDetected = errors.New("reroute loop limit reached for drone")

type Waypoint struct {
	Position detection.Point3D
	ETA      time.Time
}

// RerouteGuard prevents repeated rerouting loops for the same drone over a
// sliding cooldown window.
type RerouteGuard struct {
	mu          sync.Mutex
	maxReroutes int
	cooldown    time.Duration
	history     map[string][]time.Time
}

func NewRerouteGuard(maxReroutes int, cooldown time.Duration) *RerouteGuard {
	if maxReroutes <= 0 {
		maxReroutes = DefaultMaxReroutesPerDrone
	}
	if cooldown <= 0 {
		cooldown = 2 * time.Minute
	}
	return &RerouteGuard{
		maxReroutes: maxReroutes,
		cooldown:    cooldown,
		history:     make(map[string][]time.Time),
	}
}

func (g *RerouteGuard) Allow(droneID string, now time.Time) error {
	if g == nil {
		return nil
	}
	id := strings.TrimSpace(droneID)
	if id == "" {
		return errors.New("drone ID is required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	cutoff := now.Add(-g.cooldown)
	existing := g.history[id]
	active := existing[:0]
	for _, ts := range existing {
		if ts.After(cutoff) {
			active = append(active, ts)
		}
	}

	if len(active) >= g.maxReroutes {
		g.history[id] = active
		return ErrRerouteLoopDetected
	}

	active = append(active, now.UTC())
	g.history[id] = active
	return nil
}

func BuildRerouteProposal(id, droneID string, route []Waypoint, now time.Time, ttl time.Duration) (Proposal, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(droneID) == "" || len(route) < 2 {
		return Proposal{}, errors.New("reroute requires IDs and at least two waypoints")
	}
	if ttl <= 0 {
		return Proposal{}, errors.New("proposal TTL must be positive")
	}
	if now.IsZero() {
		return Proposal{}, errors.New("current time is required")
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
		ID:             strings.TrimSpace(id),
		DroneID:        strings.TrimSpace(droneID),
		Kind:           "reroute",
		Target:         route[len(route)-1].Position,
		ValidFrom:      now.UTC(),
		ExpiresAt:      now.UTC().Add(ttl),
		Reason:         "conflict-resolution-candidate",
		RequiresReview: true,
	}
	return p, nil
}