package rules

import (
	"errors"
	"math"
)

const geofenceBoundaryEpsilon = 1e-9

type Point struct {
	X, Y, AltitudeM float64
}

type Bounds struct {
	MinX, MinY, MaxX, MaxY     float64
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
	return p.X >= b.MinX-geofenceBoundaryEpsilon && p.X <= b.MaxX+geofenceBoundaryEpsilon &&
		p.Y >= b.MinY-geofenceBoundaryEpsilon && p.Y <= b.MaxY+geofenceBoundaryEpsilon &&
		p.AltitudeM >= b.MinAltitudeM-geofenceBoundaryEpsilon && p.AltitudeM <= b.MaxAltitudeM+geofenceBoundaryEpsilon, nil
}