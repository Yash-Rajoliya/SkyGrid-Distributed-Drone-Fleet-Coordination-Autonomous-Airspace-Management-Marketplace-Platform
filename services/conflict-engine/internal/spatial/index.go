package spatial

import (
	"errors"
	"math"
	"strings"
	"sync"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

const spatialBoundaryEpsilon = 1e-9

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
	if strings.TrimSpace(e.ID) == "" || strings.TrimSpace(e.Region) == "" {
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
	e.ID = strings.TrimSpace(e.ID)
	e.Region = strings.TrimSpace(e.Region)
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.entries[e.ID] = e
	return nil
}

func (idx *Index) Delete(id string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	delete(idx.entries, strings.TrimSpace(id))
}

// Nearby is a linear-scan baseline. Replace with an R-tree or H3-backed index
// for production-scale query volume.
func (idx *Index) Nearby(region string, center detection.Point3D, radiusMeters float64) ([]Entry, error) {
	reg := strings.TrimSpace(region)
	if reg == "" || radiusMeters < 0 || math.IsNaN(radiusMeters) || math.IsInf(radiusMeters, 0) ||
		math.IsNaN(center.X) || math.IsNaN(center.Y) || math.IsNaN(center.Z) ||
		math.IsInf(center.X, 0) || math.IsInf(center.Y, 0) || math.IsInf(center.Z, 0) {
		return nil, errors.New("region is required, center must be finite, and radius must be finite/non-negative")
	}
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	out := make([]Entry, 0)
	for _, e := range idx.entries {
		if e.Region != reg {
			continue
		}
		d := math.Hypot(e.Point.X-center.X, e.Point.Y-center.Y)
		if d <= radiusMeters+spatialBoundaryEpsilon {
			out = append(out, e)
		}
	}
	return out, nil
}