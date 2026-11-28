package authorization

import (
	"errors"
	"strings"
	"time"
)

type Principal struct {
	ID            string
	RegionID      string
	Roles         []string
	Authenticated bool
}

type AuthorizationRequest struct {
	Principal           Principal
	CommandID           string
	DroneID             string
	RegionID            string
	CurrentFenceToken   uint64
	CommandFenceToken   uint64
	ExpiresAt           time.Time
	Now                 time.Time
	EmergencyActive     bool
	HumanTakeoverActive bool
}

func containsRole(roles []string, required string) bool {
	required = strings.TrimSpace(required)
	for _, role := range roles {
		if strings.EqualFold(strings.TrimSpace(role), required) {
			return true
		}
	}
	return false
}

func AuthorizeCommand(r AuthorizationRequest) error {
	if !r.Principal.Authenticated || strings.TrimSpace(r.Principal.ID) == "" {
		return errors.New("authenticated principal is required")
	}
	if strings.TrimSpace(r.CommandID) == "" ||
		strings.TrimSpace(r.DroneID) == "" ||
		strings.TrimSpace(r.RegionID) == "" {
		return errors.New("command, drone, and region IDs are required")
	}
	if strings.TrimSpace(r.Principal.RegionID) == "" ||
		strings.TrimSpace(r.Principal.RegionID) != strings.TrimSpace(r.RegionID) {
		return errors.New("principal is not authorized for this region")
	}
	if !containsRole(r.Principal.Roles, "drone.command") &&
		!containsRole(r.Principal.Roles, "drone.emergency") {
		return errors.New("principal lacks command permission")
	}
	if r.CommandFenceToken == 0 || r.CommandFenceToken != r.CurrentFenceToken {
		return errors.New("stale fencing token")
	}
	if r.Now.IsZero() || r.ExpiresAt.IsZero() || !r.ExpiresAt.After(r.Now) {
		return errors.New("command expired")
	}
	if r.EmergencyActive && !containsRole(r.Principal.Roles, "drone.emergency") {
		return errors.New("emergency state requires emergency authorization")
	}
	if r.HumanTakeoverActive && !containsRole(r.Principal.Roles, "drone.emergency") {
		return errors.New("human takeover blocks ordinary autonomous command")
	}
	return nil
}