package rules

import (
	"errors"
	"math"
)

const altitudeBoundaryEpsilon = 1e-9

type AltitudeLimits struct {
	MinMeters float64
	MaxMeters float64
}

func (l AltitudeLimits) Validate(altitude float64) error {
	if math.IsNaN(l.MinMeters) || math.IsNaN(l.MaxMeters) ||
		math.IsNaN(altitude) || math.IsInf(altitude, 0) ||
		math.IsInf(l.MinMeters, 0) || math.IsInf(l.MaxMeters, 0) {
		return errors.New("altitude values must be finite")
	}
	if l.MaxMeters <= l.MinMeters {
		return errors.New("invalid altitude limits")
	}
	if altitude < l.MinMeters-altitudeBoundaryEpsilon ||
		altitude > l.MaxMeters+altitudeBoundaryEpsilon {
		return errors.New("altitude outside permitted envelope")
	}
	return nil
}