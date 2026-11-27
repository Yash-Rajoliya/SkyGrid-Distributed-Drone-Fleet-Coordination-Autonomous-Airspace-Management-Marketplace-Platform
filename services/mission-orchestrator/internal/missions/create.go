package missions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

var ErrInvalidMission = errors.New("invalid mission")

type CreateRequest struct {
	TenantID   string
	RegionID   string
	FleetID    string
	CreatedBy  string
	MissionType string
	Mode       string
	Priority   int
	IdempotencyKey string
}

type Repository interface {
	Create(ctx context.Context, mission state.Mission, idempotencyKey string) (state.Mission, bool, error)
	Get(ctx context.Context, tenantID, missionID string) (state.Mission, error)
	Save(ctx context.Context, mission state.Mission, expectedVersion int64) error
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (state.Mission, bool, error) {
	if s.repo == nil {
		return state.Mission{}, false, errors.New("mission repository is required")
	}
	if strings.TrimSpace(req.TenantID) == "" ||
		strings.TrimSpace(req.RegionID) == "" ||
		strings.TrimSpace(req.FleetID) == "" ||
		strings.TrimSpace(req.CreatedBy) == "" ||
		strings.TrimSpace(req.IdempotencyKey) == "" {
		return state.Mission{}, false, fmt.Errorf("%w: required field missing", ErrInvalidMission)
	}
	if req.Priority < 0 || req.Priority > 100 {
		return state.Mission{}, false, fmt.Errorf("%w: priority must be 0..100", ErrInvalidMission)
	}
	if req.Mode != "HUMAN_CONTROLLED" &&
		req.Mode != "SEMI_AUTONOMOUS" &&
		req.Mode != "FULLY_AUTONOMOUS" {
		return state.Mission{}, false, fmt.Errorf("%w: unsupported operation mode", ErrInvalidMission)
	}
	if strings.TrimSpace(req.MissionType) == "" {
		return state.Mission{}, false, fmt.Errorf("%w: mission type is required", ErrInvalidMission)
	}

	now := s.now().UTC()
	m := state.Mission{
		ID:        uuid.NewString(),
		TenantID:  req.TenantID,
		RegionID:  req.RegionID,
		FleetID:   req.FleetID,
		Status:    state.Created,
		Version:   1,
		UpdatedAt: now,
	}

	created, duplicate, err := s.repo.Create(ctx, m, req.IdempotencyKey)
	if err != nil {
		return state.Mission{}, false, fmt.Errorf("persist mission: %w", err)
	}
	return created, duplicate, nil
}