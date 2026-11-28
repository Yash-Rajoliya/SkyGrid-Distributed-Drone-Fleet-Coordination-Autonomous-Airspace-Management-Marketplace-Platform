package detection

import (
	"errors"
	"math"
	"strings"
)

const corridorBoundaryEpsilon = 1e-9

type Point2D struct {
	X float64
	Y float64
}

type Corridor struct {
	ID              string
	Centerline      []Point2D
	HalfWidthMeters float64
	MinAltitude     float64
	MaxAltitude     float64
}

type CorridorConflict struct {
	CorridorID string
	Reason     string
	Distance   float64
}

func pointSegmentDistance(p, a, b Point2D) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	length2 := dx*dx + dy*dy
	if length2 == 0 {
		return math.Hypot(p.X-a.X, p.Y-a.Y)
	}
	t := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / length2
	t = math.Max(0, math.Min(1, t))
	qx, qy := a.X+t*dx, a.Y+t*dy
	return math.Hypot(p.X-qx, p.Y-qy)
}

func ValidateCorridor(c Corridor) error {
	if strings.TrimSpace(c.ID) == "" || len(c.Centerline) < 2 {
		return errors.New("corridor requires ID and at least two centerline points")
	}
	if math.IsNaN(c.HalfWidthMeters) || math.IsInf(c.HalfWidthMeters, 0) || c.HalfWidthMeters <= 0 ||
		math.IsNaN(c.MinAltitude) || math.IsInf(c.MinAltitude, 0) ||
		math.IsNaN(c.MaxAltitude) || math.IsInf(c.MaxAltitude, 0) ||
		c.MaxAltitude <= c.MinAltitude {
		return errors.New("invalid corridor width or altitude range")
	}
	for _, pt := range c.Centerline {
		if math.IsNaN(pt.X) || math.IsNaN(pt.Y) || math.IsInf(pt.X, 0) || math.IsInf(pt.Y, 0) {
			return errors.New("corridor centerline coordinates must be finite")
		}
	}
	return nil
}

func CheckCorridorContainment(p Point3D, c Corridor) (*CorridorConflict, error) {
	if err := ValidateCorridor(c); err != nil {
		return nil, err
	}
	if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsNaN(p.Z) ||
		math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || math.IsInf(p.Z, 0) {
		return nil, errors.New("point coordinates must be finite")
	}
	if p.Z < c.MinAltitude-corridorBoundaryEpsilon || p.Z > c.MaxAltitude+corridorBoundaryEpsilon {
		return &CorridorConflict{CorridorID: c.ID, Reason: "altitude-outside-corridor"}, nil
	}

	best := math.MaxFloat64
	for i := 1; i < len(c.Centerline); i++ {
		d := pointSegmentDistance(Point2D{X: p.X, Y: p.Y}, c.Centerline[i-1], c.Centerline[i])
		if d < best {
			best = d
		}
	}
	if best > c.HalfWidthMeters+corridorBoundaryEpsilon {
		return &CorridorConflict{
			CorridorID: c.ID,
			Reason:     "outside-corridor-width",
			Distance:   best,
		}, nil
	}
	return nil, nil
}