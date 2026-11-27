package geography

import (
	"errors"
	"math"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/zones"
)

var ErrInvalidSpatialQuery = errors.New("invalid spatial query")

type Point = zones.Point
type Polygon = zones.Polygon

type SpatialMatch struct {
	ZoneID  string
	Inside  bool
	DistanceMeters float64
}

// PointInPolygon uses a ray-casting test. It is appropriate for simple
// regional polygons; production authoritative queries should use PostGIS
// geography/geometry predicates with the configured coordinate reference
// system and boundary policy.
func PointInPolygon(point Point, polygon Polygon) (bool, error) {
	if point.Latitude < -90 || point.Latitude > 90 ||
		point.Longitude < -180 || point.Longitude > 180 {
		return false, ErrInvalidSpatialQuery
	}

	if err := zones.ValidatePolygon(polygon); err != nil {
		return false, err
	}

	inside := false
	n := len(polygon.Vertices)

	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a := polygon.Vertices[i]
		b := polygon.Vertices[j]

		intersects := ((a.Latitude > point.Latitude) !=
			(b.Latitude > point.Latitude)) &&
			(point.Longitude <
				(b.Longitude-a.Longitude)*
					(point.Latitude-a.Latitude)/
					(b.Latitude-a.Latitude)+a.Longitude)

		if intersects {
			inside = !inside
		}
	}

	return inside, nil
}

// DistanceMeters calculates the approximate great-circle distance between
// two geographic points using the haversine formula.
func DistanceMeters(a, b Point) (float64, error) {
	if !validPoint(a) || !validPoint(b) {
		return 0, ErrInvalidSpatialQuery
	}

	const earthRadiusMeters = 6371008.8

	lat1 := degreesToRadians(a.Latitude)
	lat2 := degreesToRadians(b.Latitude)
	dLat := degreesToRadians(b.Latitude - a.Latitude)
	dLon := degreesToRadians(b.Longitude - a.Longitude)

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	// Floating-point rounding can move h marginally outside [0,1].
	h = math.Max(0, math.Min(1, h))

	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(h)), nil
}

func validPoint(p Point) bool {
	return !math.IsNaN(p.Latitude) &&
		!math.IsNaN(p.Longitude) &&
		!math.IsInf(p.Latitude, 0) &&
		!math.IsInf(p.Longitude, 0) &&
		p.Latitude >= -90 &&
		p.Latitude <= 90 &&
		p.Longitude >= -180 &&
		p.Longitude <= 180
}

func degreesToRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}