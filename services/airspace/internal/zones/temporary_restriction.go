package zones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidTemporaryRestriction = errors.New("invalid temporary restriction")

type TemporaryRestriction struct {
	ID             string
	RegionID       string
	Reason         string
	Polygon        Polygon
	Altitude       AltitudeBand
	EffectiveFrom  time.Time
	EffectiveUntil time.Time
	Authority      string
	Active         bool
	Version        int64
}

func ValidateTemporaryRestriction(r TemporaryRestriction) error {
	if strings.TrimSpace(r.ID) == "" ||
		strings.TrimSpace(r.RegionID) == "" ||
		strings.TrimSpace(r.Reason) == "" ||
		strings.TrimSpace(r.Authority) == "" {
		return fmt.Errorf(
			"%w: id, region, reason and authority are required",
			ErrInvalidTemporaryRestriction,
		)
	}

	if err := ValidatePolygon(r.Polygon); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTemporaryRestriction, err)
	}

	if r.Altitude.MinimumMeters < 0 ||
		r.Altitude.MaximumMeters <= r.Altitude.MinimumMeters {
		return fmt.Errorf("%w: invalid altitude band", ErrInvalidTemporaryRestriction)
	}

	if r.EffectiveFrom.IsZero() ||
		r.EffectiveUntil.IsZero() ||
		!r.EffectiveUntil.After(r.EffectiveFrom) {
		return fmt.Errorf("%w: invalid effective interval", ErrInvalidTemporaryRestriction)
	}

	if r.Version < 1 {
		return fmt.Errorf("%w: version must be positive", ErrInvalidTemporaryRestriction)
	}

	return nil
}

func (r TemporaryRestriction) EffectiveAt(t time.Time) bool {
	return r.Active &&
		!t.Before(r.EffectiveFrom) &&
		t.Before(r.EffectiveUntil)
}