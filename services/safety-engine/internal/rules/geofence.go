
package rules

import (
	"errors"
	"math"
)

type Point struct {
	X, Y, AltitudeM float64
}

type Bounds struct {
	MinX, MinY, MaxX, MaxY float64
	MinAltitudeM, MaxAltitudeM float64
}

func (b Bounds) Contains(p Point) (bool, error) {
	for _, v := range []float64{b.MinX, b.MinY, b.MaxX, b.MaxY, b.MinAltitudeM, b.MaxAltitudeM} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false, errors.New("geofence bounds must be finite")
		}
	}
	for _, v := range []float64{p.X, p.Y, p.AltitudeM} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false, errors.New("position must be finite")
		}
	}
	if b.MaxX <= b.MinX || b.MaxY <= b.MinY || b.MaxAltitudeM <= b.MinAltitudeM {
		return false, errors.New("invalid geofence bounds")
	}
	return p.X >= b.MinX && p.X <= b.MaxX &&
		p.Y >= b.MinY && p.Y <= b.MaxY &&
		p.AltitudeM >= b.MinAltitudeM && p.AltitudeM <= b.MaxAltitudeM, nil
}
