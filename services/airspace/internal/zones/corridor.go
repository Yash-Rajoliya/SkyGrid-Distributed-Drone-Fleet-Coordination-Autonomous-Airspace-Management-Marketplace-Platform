package zones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidCorridor = errors.New("invalid airspace corridor")

type Corridor struct {
	ID             string
	RegionID       string
	Name           string
	Centerline     []Point
	HalfWidthMeters float64
	Altitude       AltitudeBand
	EffectiveFrom  time.Time
	EffectiveUntil time.Time
	Active         bool
	Version        int64
}

func ValidateCorridor(c Corridor) error {
	if strings.TrimSpace(c.ID) == "" ||
		strings.TrimSpace(c.RegionID) == "" ||
		strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("%w: id, region and name are required", ErrInvalidCorridor)
	}

	if len(c.Centerline) < 2 {
		return fmt.Errorf("%w: at least two centerline points are required", ErrInvalidCorridor)
	}

	for i, point := range c.Centerline {
		if point.Latitude < -90 || point.Latitude > 90 ||
			point.Longitude < -180 || point.Longitude > 180 {
			return fmt.Errorf("%w: invalid centerline point %d", ErrInvalidCorridor, i)
		}
	}

	if c.HalfWidthMeters <= 0 {
		return fmt.Errorf("%w: half-width must be positive", ErrInvalidCorridor)
	}

	if c.Altitude.MinimumMeters < 0 ||
		c.Altitude.MaximumMeters <= c.Altitude.MinimumMeters {
		return fmt.Errorf("%w: invalid altitude band", ErrInvalidCorridor)
	}

	if c.EffectiveFrom.IsZero() ||
		c.EffectiveUntil.IsZero() ||
		!c.EffectiveUntil.After(c.EffectiveFrom) {
		return fmt.Errorf("%w: invalid effective interval", ErrInvalidCorridor)
	}

	if c.Version < 1 {
		return fmt.Errorf("%w: version must be positive", ErrInvalidCorridor)
	}

	return nil
}

func (c Corridor) EffectiveAt(t time.Time) bool {
	return c.Active &&
		!t.Before(c.EffectiveFrom) &&
		t.Before(c.EffectiveUntil)
}