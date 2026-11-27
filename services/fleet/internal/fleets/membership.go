package fleets

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	ErrDroneAlreadyMember = errors.New("drone is already a fleet member")
	ErrDroneNotMember     = errors.New("drone is not a fleet member")
	ErrInvalidMembership  = errors.New("invalid membership identifiers")
)

type MembershipRepository interface {
	IsMember(ctx context.Context, tenantID, fleetID, droneID string) (bool, error)
	AddMember(ctx context.Context, tenantID, fleetID, droneID string) error
	RemoveMember(ctx context.Context, tenantID, fleetID, droneID string) error
}

type MembershipService struct {
	repository MembershipRepository
	mu         sync.Mutex
}

func NewMembershipService(repository MembershipRepository) *MembershipService {
	return &MembershipService{repository: repository}
}

func (s *MembershipService) Add(
	ctx context.Context,
	tenantID string,
	fleetID string,
	droneID string,
) error {
	if err := validateMembershipArgs(ctx, tenantID, fleetID, droneID); err != nil {
		return err
	}
	if s == nil || s.repository == nil {
		return errors.New("membership repository is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	member, err := s.repository.IsMember(ctx, tenantID, fleetID, droneID)
	if err != nil {
		return fmt.Errorf("check fleet membership: %w", err)
	}

	if member {
		return ErrDroneAlreadyMember
	}

	if err := s.repository.AddMember(
		ctx,
		tenantID,
		fleetID,
		droneID,
	); err != nil {
		return fmt.Errorf("add fleet member: %w", err)
	}

	return nil
}

func (s *MembershipService) Remove(
	ctx context.Context,
	tenantID string,
	fleetID string,
	droneID string,
) error {
	if err := validateMembershipArgs(ctx, tenantID, fleetID, droneID); err != nil {
		return err
	}
	if s == nil || s.repository == nil {
		return errors.New("membership repository is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	member, err := s.repository.IsMember(ctx, tenantID, fleetID, droneID)
	if err != nil {
		return fmt.Errorf("check fleet membership: %w", err)
	}

	if !member {
		return ErrDroneNotMember
	}

	if err := s.repository.RemoveMember(
		ctx,
		tenantID,
		fleetID,
		droneID,
	); err != nil {
		return fmt.Errorf("remove fleet member: %w", err)
	}

	return nil
}

func validateMembershipArgs(ctx context.Context, tenantID, fleetID, droneID string) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(fleetID) == "" ||
		strings.TrimSpace(droneID) == "" {
		return ErrInvalidMembership
	}
	return nil
}