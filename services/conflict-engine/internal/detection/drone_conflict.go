
package detection

import (
	"errors"
	"math"
	"time"
)

type Point3D struct {
	X float64 // Local projected coordinates, metres.
	Y float64
	Z float64 // Altitude in metres in a single declared vertical datum.
}

type TimedPosition struct {
	Position Point3D
	Time     time.Time
}

type DroneTrack struct {
	DroneID   string
	RegionID  string
	UpdatedAt time.Time
	Track     []TimedPosition
}

type Separation struct {
	HorizontalMeters float64
	VerticalMeters   float64
	TimeBuffer       time.Duration
}

type Conflict struct {
	Kind            string
	FirstDroneID    string
	SecondDroneID   string
	At              time.Time
	HorizontalMeters float64
	VerticalMeters   float64
	Severity        string
}

func (s Separation) Validate() error {
	if s.HorizontalMeters <= 0 || s.VerticalMeters <= 0 {
		return errors.New("separation minima must be positive")
	}
	if s.TimeBuffer < 0 {
		return errors.New("time buffer cannot be negative")
	}
	return nil
}

func distance2D(a, b Point3D) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

func interpolate(track []TimedPosition, at time.Time) (Point3D, bool) {
	if len(track) == 0 {
		return Point3D{}, false
	}
	if at.Before(track[0].Time) || at.After(track[len(track)-1].Time) {
		return Point3D{}, false
	}
	for i := 1; i < len(track); i++ {
		left, right := track[i-1], track[i]
		if at.Equal(left.Time) {
			return left.Position, true
		}
		if !at.After(right.Time) {
			span := right.Time.Sub(left.Time).Seconds()
			if span <= 0 {
				return Point3D{}, false
			}
			ratio := at.Sub(left.Time).Seconds() / span
			return Point3D{
				X: left.Position.X + ratio*(right.Position.X-left.Position.X),
				Y: left.Position.Y + ratio*(right.Position.Y-left.Position.Y),
				Z: left.Position.Z + ratio*(right.Position.Z-left.Position.Z),
			}, true
		}
	}
	return track[len(track)-1].Position, at.Equal(track[len(track)-1].Time)
}

// DetectDroneConflict compares piecewise-linear tracks at shared sample times.
// The caller must choose a sampling interval small enough for its safety case.
// This method is not a certified continuous-time collision detector.
func DetectDroneConflict(a, b DroneTrack, s Separation, step time.Duration) (*Conflict, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if a.DroneID == "" || b.DroneID == "" || a.DroneID == b.DroneID {
		return nil, errors.New("two distinct drone IDs are required")
	}
	if a.RegionID == "" || a.RegionID != b.RegionID {
		return nil, errors.New("tracks must belong to the same region")
	}
	if len(a.Track) < 2 || len(b.Track) < 2 {
		return nil, errors.New("each track requires at least two points")
	}
	if step <= 0 {
		return nil, errors.New("sampling step must be positive")
	}

	start := a.Track[0].Time
	if b.Track[0].Time.After(start) {
		start = b.Track[0].Time
	}
	end := a.Track[len(a.Track)-1].Time
	if b.Track[len(b.Track)-1].Time.Before(end) {
		end = b.Track[len(b.Track)-1].Time
	}
	if end.Before(start) {
		return nil, nil
	}

	for at := start; !at.After(end); at = at.Add(step) {
		pa, oka := interpolate(a.Track, at)
		pb, okb := interpolate(b.Track, at)
		if !oka || !okb {
			continue
		}
		h := distance2D(pa, pb)
		v := math.Abs(pa.Z - pb.Z)
		if h < s.HorizontalMeters && v < s.VerticalMeters {
			return &Conflict{
				Kind: "drone-drone",
				FirstDroneID: a.DroneID,
				SecondDroneID: b.DroneID,
				At: at,
				HorizontalMeters: h,
				VerticalMeters: v,
				Severity: "separation-violation",
			}, nil
		}
	}
	return nil, nil
}
