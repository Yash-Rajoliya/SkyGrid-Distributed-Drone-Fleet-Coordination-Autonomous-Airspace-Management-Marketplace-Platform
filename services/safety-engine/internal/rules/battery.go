
package rules

import (
	"errors"
	"math"
)

func ValidateBattery(remainingPct, requiredReservePct float64) error {
	if math.IsNaN(remainingPct) || math.IsInf(remainingPct, 0) ||
		math.IsNaN(requiredReservePct) || math.IsInf(requiredReservePct, 0) {
		return errors.New("battery percentages must be finite")
	}
	if remainingPct < 0 || remainingPct > 100 ||
		requiredReservePct < 0 || requiredReservePct > 100 {
		return errors.New("battery percentages must be in [0, 100]")
	}
	if remainingPct < requiredReservePct {
		return errors.New("battery reserve below minimum")
	}
	return nil
}
