
package geo

import (
	"errors"
	"math"
)

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (c Coordinate) Validate() error {
	if c.Latitude < -90 ||
		c.Latitude > 90 ||
		c.Longitude < -180 ||
		c.Longitude > 180 {
		return errors.New("coordinate out of range")
	}

	return nil
}

// DistanceKM calculates great-circle distance between coordinates.
func DistanceKM(
	a Coordinate,
	b Coordinate,
) float64 {
	const earthRadius = 6371.0088

	lat1 := a.Latitude * math.Pi / 180
	lat2 := b.Latitude * math.Pi / 180

	dLat := lat2 - lat1
	dLon := (b.Longitude - a.Longitude) * math.Pi / 180

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	return 2 * earthRadius *
		math.Asin(math.Sqrt(h))
}
