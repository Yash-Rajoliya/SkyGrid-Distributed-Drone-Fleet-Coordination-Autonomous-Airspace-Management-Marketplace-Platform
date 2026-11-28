package takeover

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrTakeoverAlreadyActive = errors.New("human takeover already active")
	ErrTakeoverNotActive     = errors.New("human takeover is not active")
)

type Status string

const (
	StatusRequested Status = "REQUESTED"
	StatusActive    Status = "ACTIVE"
	StatusReleased  Status = "RELEASED"
	StatusRejected  Status = "REJECTED"
)

type Record struct {
	ID          string
	TenantID    string
	RegionID    string
	MissionID   string
	DroneID     string
	RequestedBy string
	Reason      string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int64
}

type Repository interface {
	GetActive(ctx context.Context, missionID string) (Record, bool, error)
	Create(ctx context.Context, record Record) error
	Transition(
		ctx context.Context,
		id string,
		expectedVersion int64,
		next Status,
		actorID string,
		at time.Time,
	) error
}

type Authorizer interface {
	AuthorizeTakeover(ctx context.Context, tenantID, missionID, actorID string) error
	AuthorizeRelease(ctx context.Context, tenantID, missionID, actorID string) error
}

type EventPublisher interface {
	PublishTakeover(ctx context.Context, record Record) error
	PublishResume(ctx context.Context, record Record) error
}

type Service struct {
	repo       Repository
	authorizer Authorizer
	publisher  EventPublisher
	now        func() time.Time
	mu         sync.Mutex
}

func NewService(repo Repository, authorizer Authorizer, publisher EventPublisher) *Service {
	return &Service{
		repo: repo, authorizer: authorizer, publisher: publisher, now: time.Now,
	}
}

func (s *Service) Request(
	ctx context.Context,
	tenantID, regionID, missionID, droneID, actorID, reason string,
) (Record, error) {
	if ctx == nil {
		return Record{}, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	if s == nil || s.repo == nil || s.authorizer == nil || s.publisher == nil {
		return Record{}, errors.New("repository, authorizer and publisher are required")
	}
	if strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(missionID) == "" ||
		strings.TrimSpace(droneID) == "" ||
		strings.TrimSpace(actorID) == "" ||
		strings.TrimSpace(reason) == "" {
		return Record{}, errors.New("takeover identity and reason fields are required")
	}
	if err := s.authorizer.AuthorizeTakeover(ctx, tenantID, missionID, actorID); err != nil {
		return Record{}, fmt.Errorf("takeover authorization denied: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	active, found, err := s.repo.GetActive(ctx, missionID)
	if err != nil {
		return Record{}, err
	}
	if found && active.Status == StatusActive {
		return Record{}, ErrTakeoverAlreadyActive
	}

	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	record := Record{
		ID:          uuidString(),
		TenantID:    strings.TrimSpace(tenantID),
		RegionID:    strings.TrimSpace(regionID),
		MissionID:   strings.TrimSpace(missionID),
		DroneID:     strings.TrimSpace(droneID),
		RequestedBy: strings.TrimSpace(actorID),
		Reason:      strings.TrimSpace(reason),
		Status:      StatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}
	if err := s.repo.Create(ctx, record); err != nil {
		return Record{}, fmt.Errorf("persist takeover: %w", err)
	}

	// The repository must atomically fence autonomous commands when takeover
	// becomes active. Publishing is backed by a transactional outbox in
	// production, so a process crash cannot lose the event.
	if err := s.publisher.PublishTakeover(ctx, record); err != nil {
		return Record{}, fmt.Errorf("takeover persisted; event delivery pending: %w", err)
	}
	return record, nil
}

func (s *Service) Release(
	ctx context.Context,
	record Record,
	actorID string,
) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s == nil || s.repo == nil || s.authorizer == nil || s.publisher == nil {
		return errors.New("repository, authorizer and publisher are required")
	}
	if strings.TrimSpace(actorID) == "" {
		return errors.New("actor_id is required")
	}
	if record.Status != StatusActive {
		return ErrTakeoverNotActive
	}
	if err := s.authorizer.AuthorizeRelease(ctx, record.TenantID, record.MissionID, actorID); err != nil {
		return fmt.Errorf("takeover release denied: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if err := s.repo.Transition(
		ctx, record.ID, record.Version, StatusReleased, actorID, now,
	); err != nil {
		return fmt.Errorf("release takeover: %w", err)
	}

	// Releasing control does not resume a mission automatically. A separate
	// mission resume workflow must re-check telemetry, route, airspace,
	// battery and safety policy.
	record.Status = StatusReleased
	record.UpdatedAt = now
	record.Version++
	if err := s.publisher.PublishResume(ctx, record); err != nil {
		return fmt.Errorf("takeover released; event delivery pending: %w", err)
	}
	return nil
}