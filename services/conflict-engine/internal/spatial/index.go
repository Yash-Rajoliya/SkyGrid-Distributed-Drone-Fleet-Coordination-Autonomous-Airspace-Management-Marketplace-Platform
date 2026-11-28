
package spatial

import (
	"errors"
	"math"
	"sync"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

type Entry struct {
	ID     string
	Region string
	Point  detection.Point3D
}

type Index struct {
	mu      sync.RWMutex
	entries map[string]Entry
}

func NewIndex() *Index {
	return &Index{entries: make(map[string]Entry)}
}

func validateEntry(e Entry) error {
	if e.ID == "" || e.Region == "" {
		return errors.New("entry ID and region are required")
	}
	p := e.Point
	if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsNaN(p.Z) ||
		math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || math.IsInf(p.Z, 0) {
		return errors.New("coordinates must be finite")
	}
	return nil
}

func (idx *Index) Upsert(e Entry) error {
	if err := validateEntry(e); err != nil {
		return err
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.entries[e.ID] = e
	return nil
}

func (idx *Index) Delete(id string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	delete(idx.entries, id)
}

// Nearby is a linear-scan baseline. Replace with an R-tree or H3-backed index
// for production-scale query volume.
func (idx *Index) Nearby(region string, center detection.Point3D, radiusMeters float64) ([]Entry, error) {
	if region == "" || radiusMeters < 0 || math.IsNaN(radiusMeters) || math.IsInf(radiusMeters, 0) {
		return nil, errors.New("region is required and radius must be finite/non-negative")
	}
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	out := make([]Entry, 0)
	for _, e := range idx.entries {
		if e.Region != region {
			continue
		}
		d := math.Hypot(e.Point.X-center.X, e.Point.Y-center.Y)
		if d <= radiusMeters {
			out = append(out, e)
		}
	}
	return out, nil
}
