
package detection

import (
	"errors"
	"math"
)

type AltitudeBand struct {
	MinMeters float64
	MaxMeters float64
}

func (b AltitudeBand) Validate() error {
	if math.IsNaN(b.MinMeters) || math.IsNaN(b.MaxMeters) ||
		math.IsInf(b.MinMeters, 0) || math.IsInf(b.MaxMeters, 0) ||
		b.MaxMeters <= b.MinMeters {
		return errors.New("invalid altitude band")
	}
	return nil
}

func AltitudeBandsOverlap(a, b AltitudeBand, requiredGap float64) (bool, error) {
	if err := a.Validate(); err != nil {
		return false, err
	}
	if err := b.Validate(); err != nil {
		return false, err
	}
	if requiredGap < 0 || math.IsNaN(requiredGap) || math.IsInf(requiredGap, 0) {
		return false, errors.New("required altitude gap must be finite and non-negative")
	}
	return a.MinMeters < b.MaxMeters+requiredGap &&
		b.MinMeters < a.MaxMeters+requiredGap, nil
}
