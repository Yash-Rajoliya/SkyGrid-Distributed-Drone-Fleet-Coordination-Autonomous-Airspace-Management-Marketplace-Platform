package emergency

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrEmergencyNotActive      = errors.New("no active emergency for drone")
	ErrEmergencyAlreadyActive  = errors.New("emergency already active with higher or equal token")
	ErrUnauthorizedEmergency   = errors.New("operator lacks emergency authority")
)

type Incident struct {
	IncidentID   string
	TenantID     string
	RegionID     string
	DroneID      string
	Reason       string
	CommandKind  string
	AuthorizedBy string
	FencingToken uint64
	Active       bool
	Approved     bool
	ActivatedAt  time.Time
	ClearedAt    time.Time
}

type Handler struct {
	mu        sync.RWMutex
	incidents map[string]Incident
}

func NewHandler() *Handler {
	return &Handler{
		incidents: make(map[string]Incident),
	}
}

func IsEmergencyCommand(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "emergency_land", "emergency_stop", "abort", "return_home", "return_to_home", "safety_hold":
		return true
	default:
		return false
	}
}

func HasEmergencyRole(roles []string) bool {
	for _, r := range roles {
		switch strings.ToLower(strings.TrimSpace(r)) {
		case "drone.emergency", "emergency_commander", "safety_supervisor", "platform_admin":
			return true
		}
	}
	return false
}

// ActivateAndApprove immediately records and approves an emergency override
// when triggered by an authorized role with a valid fencing token.
func (h *Handler) ActivateAndApprove(
	incidentID string,
	tenantID string,
	regionID string,
	droneID string,
	reason string,
	commandKind string,
	operatorID string,
	roles []string,
	fencingToken uint64,
	now time.Time,
) (Incident, error) {
	if strings.TrimSpace(incidentID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(droneID) == "" ||
		strings.TrimSpace(operatorID) == "" {
		return Incident{}, errors.New("incident, tenant, region, drone, and operator IDs are required")
	}
	if strings.TrimSpace(reason) == "" {
		return Incident{}, errors.New("emergency reason is required")
	}
	if !IsEmergencyCommand(commandKind) {
		return Incident{}, errors.New("command kind is not an allowed emergency action")
	}
	if !HasEmergencyRole(roles) {
		return Incident{}, ErrUnauthorizedEmergency
	}
	if fencingToken == 0 {
		return Incident{}, errors.New("fencing token must be positive")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	key := strings.TrimSpace(tenantID) + ":" + strings.TrimSpace(droneID)

	h.mu.Lock()
	defer h.mu.Unlock()

	if prev, ok := h.incidents[key]; ok && prev.Active && fencingToken <= prev.FencingToken {
		return Incident{}, ErrEmergencyAlreadyActive
	}

	inc := Incident{
		IncidentID:   strings.TrimSpace(incidentID),
		TenantID:     strings.TrimSpace(tenantID),
		RegionID:     strings.TrimSpace(regionID),
		DroneID:      strings.TrimSpace(droneID),
		Reason:       strings.TrimSpace(reason),
		CommandKind:  strings.ToLower(strings.TrimSpace(commandKind)),
		AuthorizedBy: strings.TrimSpace(operatorID),
		FencingToken: fencingToken,
		Active:       true,
		Approved:     true,
		ActivatedAt:  now.UTC(),
	}
	h.incidents[key] = inc
	return inc, nil
}

func (h *Handler) Clear(tenantID, droneID, operatorID string, roles []string, now time.Time) (Incident, error) {
	if !HasEmergencyRole(roles) {
		return Incident{}, ErrUnauthorizedEmergency
	}
	key := strings.TrimSpace(tenantID) + ":" + strings.TrimSpace(droneID)
	if now.IsZero() {
		now = time.Now().UTC()
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	inc, ok := h.incidents[key]
	if !ok || !inc.Active {
		return Incident{}, ErrEmergencyNotActive
	}
	inc.Active = false
	inc.ClearedAt = now.UTC()
	h.incidents[key] = inc
	return inc, nil
}

func (h *Handler) ActiveIncident(tenantID, droneID string) (Incident, bool) {
	key := strings.TrimSpace(tenantID) + ":" + strings.TrimSpace(droneID)
	h.mu.RLock()
	defer h.mu.RUnlock()
	inc, ok := h.incidents[key]
	if !ok || !inc.Active {
		return Incident{}, false
	}
	return inc, true
}