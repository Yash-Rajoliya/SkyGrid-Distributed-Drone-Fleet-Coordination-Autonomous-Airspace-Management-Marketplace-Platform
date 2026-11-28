package decision

import (
	"errors"
	"math"
)

var ErrInvalidConfidence = errors.New("invalid decision confidence")

const (
	DefaultSemiAutonomousConfidenceThreshold  = 0.80
	DefaultFullyAutonomousConfidenceThreshold = 0.90
)

type Confidence struct {
	Model     float64
	Telemetry float64
	Weather   float64
	Route     float64
	Policy    float64
}

func (c Confidence) Validate() error {
	values := []float64{c.Model, c.Telemetry, c.Weather, c.Route, c.Policy}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
			return ErrInvalidConfidence
		}
	}
	return nil
}

// Aggregate returns the conservative minimum rather than averaging away
// a weak safety-relevant signal.
func (c Confidence) Aggregate() (float64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}

	result := c.Model
	for _, value := range []float64{c.Telemetry, c.Weather, c.Route, c.Policy} {
		if value < result {
			result = value
		}
	}
	return result, nil
}

func (c Confidence) MeetsThreshold(threshold float64) (bool, error) {
	if math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < 0 || threshold > 1 {
		return false, ErrInvalidConfidence
	}
	agg, err := c.Aggregate()
	if err != nil {
		return false, err
	}
	return agg >= threshold, nil
}