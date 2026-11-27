package zones

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

var ErrInvalidRestrictedZone = errors.New("invalid restricted airspace zone")

type Point struct {
	Latitude  float64
	Longitude float64
}

type Polygon struct {
	// Vertices are ordered around the polygon. The first vertex need not
	// be repeated at the end; validation and algorithms close the ring.
	Vertices []Point
}

type AltitudeBand struct {
	MinimumMeters float64
	MaximumMeters float64
}

type RestrictedZone struct {
	ID             string
	TenantID       string
	RegionID       string
	Name           string
	Polygon        Polygon
	Altitude       AltitudeBand
	EffectiveFrom  time.Time
	EffectiveUntil time.Time
	Active         bool
	Version        int64
}

func ValidateRestrictedZone(z RestrictedZone) error {
	if strings.TrimSpace(z.ID) == "" ||
		strings.TrimSpace(z.RegionID) == "" ||
		strings.TrimSpace(z.Name) == "" {
		return fmt.Errorf("%w: id, region and name are required", ErrInvalidRestrictedZone)
	}

	if err := ValidatePolygon(z.Polygon); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRestrictedZone, err)
	}

	if math.IsNaN(z.Altitude.MinimumMeters) ||
		math.IsNaN(z.Altitude.MaximumMeters) ||
		math.IsInf(z.Altitude.MinimumMeters, 0) ||
		math.IsInf(z.Altitude.MaximumMeters, 0) ||
		z.Altitude.MinimumMeters < 0 ||
		z.Altitude.MaximumMeters <= z.Altitude.MinimumMeters {
		return fmt.Errorf("%w: invalid altitude band", ErrInvalidRestrictedZone)
	}

	if z.EffectiveFrom.IsZero() || z.EffectiveUntil.IsZero() ||
		!z.EffectiveUntil.After(z.EffectiveFrom) {
		return fmt.Errorf("%w: invalid effective interval", ErrInvalidRestrictedZone)
	}

	if z.Version < 1 {
		return fmt.Errorf("%w: version must be positive", ErrInvalidRestrictedZone)
	}

	return nil
}

func (z RestrictedZone) EffectiveAt(t time.Time) bool {
	return z.Active &&
		!t.Before(z.EffectiveFrom) &&
		t.Before(z.EffectiveUntil)
}

func (z RestrictedZone) BlocksAltitude(altitudeMeters float64) bool {
	return altitudeMeters >= z.Altitude.MinimumMeters &&
		altitudeMeters <= z.Altitude.MaximumMeters
}

func ValidatePolygon(p Polygon) error {
	if len(p.Vertices) < 3 {
		return errors.New("polygon requires at least three vertices")
	}

	for i, point := range p.Vertices {
		if math.IsNaN(point.Latitude) ||
			math.IsNaN(point.Longitude) ||
			math.IsInf(point.Latitude, 0) ||
			math.IsInf(point.Longitude, 0) ||
			point.Latitude < -90 ||
			point.Latitude > 90 ||
			point.Longitude < -180 ||
			point.Longitude > 180 {
			return fmt.Errorf("vertex %d has invalid coordinates", i)
		}
	}

	// Reject consecutive duplicate points.
	for i := range p.Vertices {
		next := (i + 1) % len(p.Vertices)
		if p.Vertices[i] == p.Vertices[next] {
			return fmt.Errorf("vertices %d and %d are identical", i, next)
		}
	}

	if math.Abs(signedArea(p.Vertices)) < 1e-12 {
		return errors.New("polygon area is zero or degenerate")
	}

	if selfIntersects(p.Vertices) {
		return errors.New("polygon self-intersects")
	}

	return nil
}

func signedArea(vertices []Point) float64 {
	var area float64
	for i, p := range vertices {
		q := vertices[(i+1)%len(vertices)]
		area += p.Longitude*q.Latitude - q.Longitude*p.Latitude
	}
	return area / 2
}

func selfIntersects(vertices []Point) bool {
	n := len(vertices)
	for i := 0; i < n; i++ {
		a1 := vertices[i]
		a2 := vertices[(i+1)%n]

		for j := i + 1; j < n; j++ {
			// Adjacent edges share an endpoint by design.
			if j == i ||
				j == (i+1)%n ||
				(i == 0 && j == n-1) {
				continue
			}

			b1 := vertices[j]
			b2 := vertices[(j+1)%n]

			if segmentsIntersect(a1, a2, b1, b2) {
				return true
			}
		}
	}
	return false
}

func segmentsIntersect(a, b, c, d Point) bool {
	orient := func(p, q, r Point) float64 {
		return (q.Longitude-p.Longitude)*(r.Latitude-p.Latitude) -
			(q.Latitude-p.Latitude)*(r.Longitude-p.Longitude)
	}

	o1 := orient(a, b, c)
	o2 := orient(a, b, d)
	o3 := orient(c, d, a)
	o4 := orient(c, d, b)

	return ((o1 > 0 && o2 < 0) || (o1 < 0 && o2 > 0)) &&
		((o3 > 0 && o4 < 0) || (o3 < 0 && o4 > 0))
}