
package detection

import (
	"errors"
	"math"
)

type Point2D struct {
	X float64
	Y float64
}

type Corridor struct {
	ID             string
	Centerline     []Point2D
	HalfWidthMeters float64
	MinAltitude    float64
	MaxAltitude    float64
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
	if c.ID == "" || len(c.Centerline) < 2 {
		return errors.New("corridor requires ID and at least two centerline points")
	}
	if c.HalfWidthMeters <= 0 || c.MaxAltitude <= c.MinAltitude {
		return errors.New("invalid corridor width or altitude range")
	}
	return nil
}

func CheckCorridorContainment(p Point3D, c Corridor) (*CorridorConflict, error) {
	if err := ValidateCorridor(c); err != nil {
		return nil, err
	}
	if p.Z < c.MinAltitude || p.Z > c.MaxAltitude {
		return &CorridorConflict{CorridorID: c.ID, Reason: "altitude-outside-corridor"}, nil
	}

	best := math.MaxFloat64
	for i := 1; i < len(c.Centerline); i++ {
		d := pointSegmentDistance(Point2D{X: p.X, Y: p.Y}, c.Centerline[i-1], c.Centerline[i])
		if d < best {
			best = d
		}
	}
	if best > c.HalfWidthMeters {
		return &CorridorConflict{
			CorridorID: c.ID,
			Reason: "outside-corridor-width",
			Distance: best,
		}, nil
	}
	return nil, nil
}
