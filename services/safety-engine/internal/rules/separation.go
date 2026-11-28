package rules

import (
	"errors"
	"math"
)

const separationBoundaryEpsilon = 1e-9

type Position3D struct {
	X, Y, Z float64
}

type SeparationMinimum struct {
	HorizontalMeters float64
	VerticalMeters   float64
}

func (s SeparationMinimum) Conflicts(a, b Position3D) (bool, error) {
	if s.HorizontalMeters <= 0 || s.VerticalMeters <= 0 ||
		math.IsNaN(s.HorizontalMeters) || math.IsNaN(s.VerticalMeters) ||
		math.IsInf(s.HorizontalMeters, 0) || math.IsInf(s.VerticalMeters, 0) {
		return false, errors.New("separation minima must be finite and positive")
	}
	for _, v := range []float64{a.X, a.Y, a.Z, b.X, b.Y, b.Z} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false, errors.New("positions must be finite")
		}
	}
	horizontal := math.Hypot(a.X-b.X, a.Y-b.Y)
	vertical := math.Abs(a.Z - b.Z)
	return horizontal+separationBoundaryEpsilon < s.HorizontalMeters &&
		vertical+separationBoundaryEpsilon < s.VerticalMeters, nil
}