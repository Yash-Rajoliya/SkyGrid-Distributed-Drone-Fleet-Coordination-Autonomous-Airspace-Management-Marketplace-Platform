package validation

import (
	"errors"
	"math"
	"strings"
	"time"
)

type Mission struct {
	ID               string
	RegionID         string
	DroneID          string
	MissionType      string
	AutonomyMode     string
	CreatedAt        time.Time
	Deadline         time.Time
	RequiredBattery  float64
	AirspaceReserved bool
	HumanApproved    bool
}

func ValidateMission(m Mission, now time.Time) error {
	if strings.TrimSpace(m.ID) == "" ||
		strings.TrimSpace(m.RegionID) == "" ||
		strings.TrimSpace(m.DroneID) == "" ||
		strings.TrimSpace(m.MissionType) == "" {
		return errors.New("mission identity, region, drone, and type are required")
	}
	if now.IsZero() || m.CreatedAt.IsZero() || m.Deadline.IsZero() {
		return errors.New("mission timestamps are required")
	}
	if m.Deadline.Before(m.CreatedAt) || !m.Deadline.After(now) {
		return errors.New("mission deadline is invalid")
	}
	if math.IsNaN(m.RequiredBattery) || math.IsInf(m.RequiredBattery, 0) ||
		m.RequiredBattery < 0 || m.RequiredBattery > 100 {
		return errors.New("required battery must be between 0 and 100")
	}
	switch strings.ToLower(strings.TrimSpace(m.AutonomyMode)) {
	case "human-controlled", "semi-autonomous", "fully-autonomous":
	default:
		return errors.New("unsupported autonomy mode")
	}
	if !m.AirspaceReserved {
		return errors.New("airspace reservation is required")
	}
	if strings.EqualFold(strings.TrimSpace(m.AutonomyMode), "semi-autonomous") && !m.HumanApproved {
		return errors.New("semi-autonomous mission requires human approval")
	}
	return nil
}