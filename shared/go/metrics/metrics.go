
package metrics

import (
	"sync"
	"time"
)

type Registry struct {
	mu        sync.RWMutex
	counters  map[string]uint64
	durations map[string][]time.Duration
}

func NewRegistry() *Registry {
	return &Registry{
		counters:  make(map[string]uint64),
		durations: make(map[string][]time.Duration),
	}
}

func (r *Registry) Inc(name string) {
	r.Add(name, 1)
}

func (r *Registry) Add(name string, n uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.counters[name] += n
}

func (r *Registry) Observe(
	name string,
	d time.Duration,
) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.durations[name] = append(
		r.durations[name],
		d,
	)
}

func (r *Registry) Snapshot() (
	map[string]uint64,
	map[string][]time.Duration,
) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	counters := make(
		map[string]uint64,
		len(r.counters),
	)

	for k, v := range r.counters {
		counters[k] = v
	}

	durations := make(
		map[string][]time.Duration,
		len(r.durations),
	)

	for k, v := range r.durations {
		durations[k] = append(
			[]time.Duration(nil),
			v...,
		)
	}

	return counters, durations
}
