package geography

import (
	"errors"
	"math"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/airspace/internal/zones"
)

var ErrInvalidSpatialQuery = errors.New("invalid spatial query")

const coordEpsilon = 1e-9

type Point = zones.Point
type Polygon = zones.Polygon

type SpatialMatch struct {
	ZoneID         string
	Inside         bool
	DistanceMeters float64
}

// PointInPolygon checks whether a point lies inside or on the boundary of a
// simple regional polygon. Boundary points (vertices and collinear segments) are
// treated as contained so geofence edge/vertex queries do not fail on rounding.
func PointInPolygon(point Point, polygon Polygon) (bool, error) {
	if !validPoint(point) {
		return false, ErrInvalidSpatialQuery
	}

	if err := zones.ValidatePolygon(polygon); err != nil {
		return false, err
	}

	n := len(polygon.Vertices)
	for _, v := range polygon.Vertices {
		if !validPoint(v) {
			return false, ErrInvalidSpatialQuery
		}
		if pointsNearlyEqual(point, v) {
			return true, nil
		}
	}

	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		if pointOnSegment(point, polygon.Vertices[j], polygon.Vertices[i]) {
			return true, nil
		}
	}

	inside := false
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a := polygon.Vertices[i]
		b := polygon.Vertices[j]

		dLat := b.Latitude - a.Latitude
		if math.Abs(dLat) <= coordEpsilon {
			continue
		}

		intersects := ((a.Latitude > point.Latitude) !=
			(b.Latitude > point.Latitude)) &&
			(point.Longitude <
				(b.Longitude-a.Longitude)*
					(point.Latitude-a.Latitude)/
					dLat+a.Longitude)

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

	if pointsNearlyEqual(a, b) {
		return 0, nil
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

func pointsNearlyEqual(a, b Point) bool {
	return math.Abs(a.Latitude-b.Latitude) <= coordEpsilon &&
		math.Abs(a.Longitude-b.Longitude) <= coordEpsilon
}

func pointOnSegment(p, a, b Point) bool {
	cross := (p.Longitude-a.Longitude)*(b.Latitude-a.Latitude) -
		(p.Latitude-a.Latitude)*(b.Longitude-a.Longitude)
	if math.Abs(cross) > coordEpsilon {
		return false
	}

	minLat := math.Min(a.Latitude, b.Latitude) - coordEpsilon
	maxLat := math.Max(a.Latitude, b.Latitude) + coordEpsilon
	minLon := math.Min(a.Longitude, b.Longitude) - coordEpsilon
	maxLon := math.Max(a.Longitude, b.Longitude) + coordEpsilon

	return p.Latitude >= minLat && p.Latitude <= maxLat &&
		p.Longitude >= minLon && p.Longitude <= maxLon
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