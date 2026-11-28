package detection

import (
	"errors"
	"math"
	"strings"
)

const zoneBoundaryEpsilon = 1e-9

type Polygon struct {
	ID     string
	Region string
	Points []Point2D
}

type RestrictedZone struct {
	Polygon     Polygon
	MinAltitude float64
	MaxAltitude float64
}

func (z RestrictedZone) Validate() error {
	if strings.TrimSpace(z.Polygon.ID) == "" ||
		strings.TrimSpace(z.Polygon.Region) == "" ||
		len(z.Polygon.Points) < 3 {
		return errors.New("restricted zone requires ID, region, and polygon")
	}
	if math.IsNaN(z.MinAltitude) || math.IsNaN(z.MaxAltitude) ||
		math.IsInf(z.MinAltitude, 0) || math.IsInf(z.MaxAltitude, 0) ||
		z.MaxAltitude <= z.MinAltitude {
		return errors.New("invalid restricted-zone altitude range")
	}
	for _, p := range z.Polygon.Points {
		if math.IsNaN(p.X) || math.IsNaN(p.Y) ||
			math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			return errors.New("polygon coordinates must be finite")
		}
	}
	return nil
}

// PointInPolygon uses ray casting. Boundary points and vertices are treated as inside.
func PointInPolygon(p Point2D, polygon []Point2D) bool {
	if len(polygon) < 3 || math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
		return false
	}
	for _, v := range polygon {
		if math.Abs(p.X-v.X) <= zoneBoundaryEpsilon && math.Abs(p.Y-v.Y) <= zoneBoundaryEpsilon {
			return true
		}
	}

	inside := false
	for i, j := 0, len(polygon)-1; i < len(polygon); j, i = i, i+1 {
		a, b := polygon[i], polygon[j]
		cross := (p.X-a.X)*(b.Y-a.Y) - (p.Y-a.Y)*(b.X-a.X)
		if math.Abs(cross) <= zoneBoundaryEpsilon &&
			p.X >= math.Min(a.X, b.X)-zoneBoundaryEpsilon && p.X <= math.Max(a.X, b.X)+zoneBoundaryEpsilon &&
			p.Y >= math.Min(a.Y, b.Y)-zoneBoundaryEpsilon && p.Y <= math.Max(a.Y, b.Y)+zoneBoundaryEpsilon {
			return true
		}

		dY := b.Y - a.Y
		if math.Abs(dY) <= zoneBoundaryEpsilon {
			continue
		}

		intersects := (a.Y > p.Y) != (b.Y > p.Y) &&
			p.X < (b.X-a.X)*(p.Y-a.Y)/dY+a.X
		if intersects {
			inside = !inside
		}
	}
	return inside
}

func CheckRestrictedZone(p Point3D, region string, z RestrictedZone) (bool, error) {
	if err := z.Validate(); err != nil {
		return false, err
	}
	if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsNaN(p.Z) ||
		math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || math.IsInf(p.Z, 0) {
		return false, errors.New("point coordinates must be finite")
	}
	if strings.TrimSpace(region) != strings.TrimSpace(z.Polygon.Region) {
		return false, nil
	}
	if p.Z < z.MinAltitude-zoneBoundaryEpsilon || p.Z > z.MaxAltitude+zoneBoundaryEpsilon {
		return false, nil
	}
	return PointInPolygon(Point2D{X: p.X, Y: p.Y}, z.Polygon.Points), nil
}