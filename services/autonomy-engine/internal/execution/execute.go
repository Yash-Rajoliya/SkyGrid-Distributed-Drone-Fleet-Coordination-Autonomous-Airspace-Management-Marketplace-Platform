package execution

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrExecutionBlocked = errors.New("autonomous execution blocked")

type Authorization struct {
	Authorized      bool
	AuthorizedAt    time.Time
	ExpiresAt       time.Time
	LeaseToken      uint64
	PolicyVersion   string
	AuthorizationID string
}

type SafetyResult struct {
	Allowed       bool
	Reason        string
	SafetyVersion string
}

type Gate interface {
	Authorize(ctx context.Context, command ProposedCommand) (Authorization, error)
	ValidateSafety(ctx context.Context, command ProposedCommand) (SafetyResult, error)
	Sign(ctx context.Context, command ProposedCommand, authorization Authorization) ([]byte, error)
}

type Sender interface {
	Send(ctx context.Context, command ProposedCommand, signedEnvelope []byte) error
}

type State interface {
	HumanTakeoverActive(ctx context.Context, missionID string) (bool, error)
	SafetyHoldActive(ctx context.Context, missionID string) (bool, error)
}

type Executor struct {
	gate   Gate
	sender Sender
	state  State
	now    func() time.Time
}

func NewExecutor(gate Gate, sender Sender, state State) *Executor {
	return &Executor{gate: gate, sender: sender, state: state, now: time.Now}
}

func (e *Executor) Execute(ctx context.Context, command ProposedCommand) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if e == nil || e.gate == nil || e.sender == nil || e.state == nil {
		return errors.New("gate, sender and state dependencies are required")
	}

	nowFn := e.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if strings.TrimSpace(command.ID) == "" ||
		strings.TrimSpace(command.MissionID) == "" ||
		strings.TrimSpace(command.DroneID) == "" ||
		command.Sequence == 0 {
		return errors.New("invalid command")
	}
	if command.ExpiresAt.IsZero() || !now.Before(command.ExpiresAt) || command.ExpiresAt.Before(command.CreatedAt) {
		return errors.New("command expired or has invalid timestamps")
	}

	takeover, err := e.state.HumanTakeoverActive(ctx, command.MissionID)
	if err != nil {
		return fmt.Errorf("check takeover state: %w", err)
	}
	if takeover {
		return ErrExecutionBlocked
	}

	hold, err := e.state.SafetyHoldActive(ctx, command.MissionID)
	if err != nil {
		return fmt.Errorf("check safety hold: %w", err)
	}
	if hold {
		return ErrExecutionBlocked
	}

	authorization, err := e.gate.Authorize(ctx, command)
	if err != nil {
		return fmt.Errorf("authorize command: %w", err)
	}
	if !authorization.Authorized ||
		strings.TrimSpace(authorization.AuthorizationID) == "" ||
		strings.TrimSpace(authorization.PolicyVersion) == "" ||
		authorization.LeaseToken == 0 ||
		authorization.ExpiresAt.IsZero() ||
		!now.Before(authorization.ExpiresAt) {
		return fmt.Errorf("%w: invalid or expired authorization", ErrExecutionBlocked)
	}

	safety, err := e.gate.ValidateSafety(ctx, command)
	if err != nil {
		return fmt.Errorf("safety validation failed: %w", err)
	}
	if !safety.Allowed || strings.TrimSpace(safety.SafetyVersion) == "" {
		return fmt.Errorf("%w: %s", ErrExecutionBlocked, safety.Reason)
	}

	// Signing is performed only after independent authorization and safety
	// checks. The signer must bind the complete command, sequence, expiry,
	// region, mission and fencing token into the signed envelope.
	envelope, err := e.gate.Sign(ctx, command, authorization)
	if err != nil {
		return fmt.Errorf("sign command: %w", err)
	}
	if len(envelope) == 0 {
		return errors.New("signer returned empty envelope")
	}

	// This service submits a command; it must not interpret transport
	// acceptance as proof that the drone executed it.
	if err := e.sender.Send(ctx, command, envelope); err != nil {
		return fmt.Errorf("send signed command: %w", err)
	}
	return nil
}