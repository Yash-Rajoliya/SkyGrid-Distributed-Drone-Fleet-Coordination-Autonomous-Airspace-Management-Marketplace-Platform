package missions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/mission-orchestrator/internal/state"
)

var (
	ErrInvalidMission   = errors.New("invalid mission")
	ErrOutOfOrderCmd    = errors.New("out of order mission command")
	ErrDuplicateCommand = errors.New("duplicate mission command")
)

type CreateRequest struct {
	TenantID       string
	RegionID       string
	FleetID        string
	CreatedBy      string
	MissionType    string
	Mode           string
	Priority       int
	IdempotencyKey string
}

type CommandExecutionRequest struct {
	TenantID       string
	MissionID      string
	CommandID      string
	IdempotencyKey string
	Sequence       int64
	Action         string
	ExpectedVer    int64
	Now            time.Time
}

type Repository interface {
	Create(ctx context.Context, mission state.Mission, idempotencyKey string) (state.Mission, bool, error)
	Get(ctx context.Context, tenantID, missionID string) (state.Mission, error)
	Save(ctx context.Context, mission state.Mission, expectedVersion int64) error
}

type Service struct {
	repo Repository
	now  func() time.Time

	mu             sync.Mutex
	lastSeqByMission map[string]int64
	seenCmds       map[string]state.Mission
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:             repo,
		now:              time.Now,
		lastSeqByMission: make(map[string]int64),
		seenCmds:         make(map[string]state.Mission),
	}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (state.Mission, bool, error) {
	if ctx == nil {
		return state.Mission{}, false, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return state.Mission{}, false, err
	}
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

	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	m := state.Mission{
		ID:          uuid.NewString(),
		TenantID:    strings.TrimSpace(req.TenantID),
		RegionID:    strings.TrimSpace(req.RegionID),
		FleetID:     strings.TrimSpace(req.FleetID),
		CreatedBy:   strings.TrimSpace(req.CreatedBy),
		MissionType: strings.TrimSpace(req.MissionType),
		Mode:        req.Mode,
		Priority:    req.Priority,
		Status:      state.Created,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, duplicate, err := s.repo.Create(ctx, m, strings.TrimSpace(req.IdempotencyKey))
	if err != nil {
		return state.Mission{}, false, fmt.Errorf("persist mission: %w", err)
	}
	return created, duplicate, nil
}

// ExecuteCommand enforces monotonic command sequence ordering and idempotency
// for lifecycle commands on a mission.
func (s *Service) ExecuteCommand(
	ctx context.Context,
	req CommandExecutionRequest,
	fn func(ctx context.Context, m state.Mission) (state.Mission, error),
) (state.Mission, bool, error) {
	if ctx == nil {
		return state.Mission{}, false, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return state.Mission{}, false, err
	}
	if s.repo == nil || fn == nil {
		return state.Mission{}, false, errors.New("repository and execution handler are required")
	}
	if strings.TrimSpace(req.TenantID) == "" || strings.TrimSpace(req.MissionID) == "" {
		return state.Mission{}, false, fmt.Errorf("%w: tenant_id and mission_id are required", ErrInvalidMission)
	}
	if req.Sequence <= 0 {
		return state.Mission{}, false, fmt.Errorf("%w: sequence must be positive", ErrOutOfOrderCmd)
	}

	missionKey := strings.TrimSpace(req.TenantID) + ":" + strings.TrimSpace(req.MissionID)
	idemKey := strings.TrimSpace(req.IdempotencyKey)
	if idemKey == "" && strings.TrimSpace(req.CommandID) != "" {
		idemKey = missionKey + ":cmd:" + strings.TrimSpace(req.CommandID)
	}

	s.mu.Lock()
	if s.seenCmds == nil {
		s.seenCmds = make(map[string]state.Mission)
	}
	if s.lastSeqByMission == nil {
		s.lastSeqByMission = make(map[string]int64)
	}
	if idemKey != "" {
		if prev, ok := s.seenCmds[idemKey]; ok {
			s.mu.Unlock()
			return prev, true, nil
		}
	}
	lastSeq := s.lastSeqByMission[missionKey]
	if req.Sequence <= lastSeq {
		s.mu.Unlock()
		return state.Mission{}, false, fmt.Errorf("%w: got sequence %d, last applied %d", ErrOutOfOrderCmd, req.Sequence, lastSeq)
	}
	s.mu.Unlock()

	current, err := s.repo.Get(ctx, req.TenantID, req.MissionID)
	if err != nil {
		return state.Mission{}, false, err
	}

	updated, err := fn(ctx, current)
	if err != nil {
		return state.Mission{}, false, err
	}

	s.mu.Lock()
	if idemKey != "" {
		s.seenCmds[idemKey] = updated
	}
	if req.Sequence > s.lastSeqByMission[missionKey] {
		s.lastSeqByMission[missionKey] = req.Sequence
	}
	s.mu.Unlock()

	return updated, false, nil
}