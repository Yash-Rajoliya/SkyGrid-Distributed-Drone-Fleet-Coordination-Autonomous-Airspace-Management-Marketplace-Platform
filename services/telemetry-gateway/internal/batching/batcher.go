package batching

import (
	"errors"
	"sync"
	"time"
)

var ErrInvalidBatchSize = errors.New("batch max size must be positive")

type Batcher[T any] struct {
	mu       sync.Mutex
	maxSize  int
	maxDelay time.Duration
	items    []T
	lastFlsh time.Time
}

func New[T any](maxSize int, maxDelay time.Duration) (*Batcher[T], error) {
	if maxSize <= 0 {
		return nil, ErrInvalidBatchSize
	}
	if maxDelay < 0 {
		maxDelay = 0
	}
	return &Batcher[T]{
		maxSize:  maxSize,
		maxDelay: maxDelay,
		items:    make([]T, 0, maxSize),
	}, nil
}

// Add appends item and returns a ready batch slice when the batch reaches
// maxSize. If the batch already holds maxSize items, it flushes the full
// batch first before adding the incoming item.
func (b *Batcher[T]) Add(item T, now time.Time) (flushed []T, count int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.items) >= b.maxSize {
		flushed = b.drainLocked(now)
	}

	b.items = append(b.items, item)
	if len(b.items) >= b.maxSize {
		ready := b.drainLocked(now)
		return append(flushed, ready...), len(b.items)
	}

	return flushed, len(b.items)
}

func (b *Batcher[T]) FlushIfDue(now time.Time) []T {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.items) == 0 {
		return nil
	}
	if b.maxSize > 0 && len(b.items) >= b.maxSize {
		return b.drainLocked(now)
	}
	if b.maxDelay > 0 && !b.lastFlsh.IsZero() && now.Sub(b.lastFlsh) >= b.maxDelay {
		return b.drainLocked(now)
	}
	return nil
}

func (b *Batcher[T]) Flush(now time.Time) []T {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.items) == 0 {
		return nil
	}
	return b.drainLocked(now)
}

func (b *Batcher[T]) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.items)
}

func (b *Batcher[T]) drainLocked(now time.Time) []T {
	out := make([]T, len(b.items))
	copy(out, b.items)
	b.items = b.items[:0]
	if !now.IsZero() {
		b.lastFlsh = now.UTC()
	}
	return out
}