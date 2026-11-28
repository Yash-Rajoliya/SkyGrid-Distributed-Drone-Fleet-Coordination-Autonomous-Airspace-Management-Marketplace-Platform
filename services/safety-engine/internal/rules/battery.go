package rules

import (
	"errors"
	"math"
)

const batteryBoundaryEpsilon = 1e-9

func ValidateBattery(remainingPct, requiredReservePct float64) error {
	if math.IsNaN(remainingPct) || math.IsInf(remainingPct, 0) ||
		math.IsNaN(requiredReservePct) || math.IsInf(requiredReservePct, 0) {
		return errors.New("battery percentages must be finite")
	}
	if remainingPct < -batteryBoundaryEpsilon || remainingPct > 100+batteryBoundaryEpsilon ||
		requiredReservePct < -batteryBoundaryEpsilon || requiredReservePct > 100+batteryBoundaryEpsilon {
		return errors.New("battery percentages must be in [0, 100]")
	}
	if remainingPct+batteryBoundaryEpsilon < requiredReservePct {
		return errors.New("battery reserve below minimum")
	}
	return nil
}