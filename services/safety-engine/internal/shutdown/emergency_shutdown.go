
package shutdown

import (
	"context"
	"errors"
	"sync"
	"time"
)

type State struct {
	Active       bool
	Reason       string
	ActivatedAt  time.Time
	FencingToken uint64
}

type Store interface {
	// Activate must atomically persist emergency state and advance the fence.
	Activate(ctx context.Context, reason string, at time.Time) (State, error)
	Get(ctx context.Context) (State, error)
}

type Controller struct {
	store Store
	mu    sync.Mutex
}

func NewController(store Store) (*Controller, error) {
	if store == nil {
		return nil, errors.New("emergency state store is required")
	}
	return &Controller{store: store}, nil
}

func (c *Controller) Activate(ctx context.Context, reason string, now time.Time) (State, error) {
	if reason == "" || now.IsZero() {
		return State{}, errors.New("emergency reason and timestamp are required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	// Durable fencing is delegated to Store. A process-local mutex alone
	// cannot coordinate multiple service replicas.
	state, err := c.store.Activate(ctx, reason, now)
	if err != nil {
		return State{}, err
	}
	if !state.Active || state.FencingToken == 0 {
		return State{}, errors.New("store returned an invalid emergency state")
	}
	return state, nil
}

func (c *Controller) Current(ctx context.Context) (State, error) {
	return c.store.Get(ctx)
}
