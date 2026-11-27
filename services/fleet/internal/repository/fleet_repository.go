package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrFleetNotFound = errors.New("fleet not found")
	ErrFleetExists   = errors.New("fleet already exists")
)

type Fleet struct {
	ID                 string
	TenantID           string
	RegionID           string
	Name               string
	Status             string
	OperationMode      string
	DroneCount         int
	ActiveDroneCount   int
	ActiveMissionCount int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type FleetRepository interface {
	Create(ctx context.Context, fleet Fleet) error
	Get(ctx context.Context, tenantID, fleetID string) (Fleet, error)
	Update(ctx context.Context, fleet Fleet) error
	Delete(ctx context.Context, tenantID, fleetID string) error
	ListByTenant(ctx context.Context, tenantID string) ([]Fleet, error)
}

type InMemoryRepository struct {
	mu     sync.RWMutex
	fleets map[string]Fleet
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		fleets: make(map[string]Fleet),
	}
}

func (r *InMemoryRepository) Create(
	ctx context.Context,
	fleet Fleet,
) error {
	if err := contextErr(ctx); err != nil {
		return err
	}

	if strings.TrimSpace(fleet.ID) == "" || strings.TrimSpace(fleet.TenantID) == "" {
		return errors.New("fleet id and tenant id are required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	k := key(fleet.TenantID, fleet.ID)
	if _, exists := r.fleets[k]; exists {
		return ErrFleetExists
	}

	now := time.Now().UTC()
	if fleet.CreatedAt.IsZero() {
		fleet.CreatedAt = now
	}
	if fleet.UpdatedAt.IsZero() {
		fleet.UpdatedAt = fleet.CreatedAt
	}

	r.fleets[k] = fleet

	return nil
}

func (r *InMemoryRepository) Get(
	ctx context.Context,
	tenantID string,
	fleetID string,
) (Fleet, error) {
	if err := contextErr(ctx); err != nil {
		return Fleet{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	fleet, ok := r.fleets[key(tenantID, fleetID)]
	if !ok {
		return Fleet{}, ErrFleetNotFound
	}

	return fleet, nil
}

func (r *InMemoryRepository) Update(
	ctx context.Context,
	fleet Fleet,
) error {
	if err := contextErr(ctx); err != nil {
		return err
	}

	if strings.TrimSpace(fleet.ID) == "" || strings.TrimSpace(fleet.TenantID) == "" {
		return errors.New("fleet id and tenant id are required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	k := key(fleet.TenantID, fleet.ID)

	existing, exists := r.fleets[k]
	if !exists {
		return ErrFleetNotFound
	}

	if fleet.CreatedAt.IsZero() {
		fleet.CreatedAt = existing.CreatedAt
	}
	fleet.UpdatedAt = time.Now().UTC()
	r.fleets[k] = fleet

	return nil
}

func (r *InMemoryRepository) Delete(
	ctx context.Context,
	tenantID string,
	fleetID string,
) error {
	if err := contextErr(ctx); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	k := key(tenantID, fleetID)

	if _, exists := r.fleets[k]; !exists {
		return ErrFleetNotFound
	}

	delete(r.fleets, k)

	return nil
}

func (r *InMemoryRepository) ListByTenant(
	ctx context.Context,
	tenantID string,
) ([]Fleet, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}

	if strings.TrimSpace(tenantID) == "" {
		return nil, errors.New("tenant id is required")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Fleet, 0)

	for _, fleet := range r.fleets {
		if fleet.TenantID == tenantID {
			result = append(result, fleet)
		}
	}

	return result, nil
}

func key(tenantID, fleetID string) string {
	return tenantID + ":" + fleetID
}

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("context must not be nil")
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}