package commands

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/audit/internal/events"
)

type Entry struct {
	CommandID      string
	IdempotencyKey string
	TenantID       string
	RegionID       string
	DroneID        string
	ActorID        string
	ActorRole      string
	CommandKind    string
	FencingToken   uint64
	Status         string
	Reason         string
	RecordedAt     time.Time
	AuditEvent     events.AuditEvent
}

type Trail struct {
	mu      sync.RWMutex
	entries []Entry
}

func NewTrail() *Trail {
	return &Trail{}
}

func (t *Trail) RecordCommand(
	commandID string,
	idempotencyKey string,
	tenantID string,
	regionID string,
	droneID string,
	actorID string,
	actorRole string,
	commandKind string,
	fencingToken uint64,
	status string,
	reason string,
	recordedAt time.Time,
) (Entry, error) {
	if strings.TrimSpace(commandID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(droneID) == "" ||
		strings.TrimSpace(actorID) == "" ||
		strings.TrimSpace(commandKind) == "" ||
		strings.TrimSpace(status) == "" {
		return Entry{}, errors.New("command_id, tenant_id, region_id, drone_id, actor_id, command_kind, and status are required")
	}
	if recordedAt.IsZero() {
		recordedAt = time.Now().UTC()
	}

	meta := map[string]string{
		"command_kind": strings.TrimSpace(commandKind),
	}
	if strings.TrimSpace(idempotencyKey) != "" {
		meta["idempotency_key"] = strings.TrimSpace(idempotencyKey)
	}
	if strings.TrimSpace(reason) != "" {
		meta["reason"] = strings.TrimSpace(reason)
	}

	ev, err := events.NewAuditEvent(
		"aud-cmd-"+strings.TrimSpace(commandID)+"-"+strings.TrimSpace(status),
		tenantID,
		regionID,
		actorID,
		actorRole,
		events.CategoryCommand,
		"command."+strings.TrimSpace(status),
		strings.TrimSpace(droneID),
		strings.TrimSpace(status),
		fencingToken,
		recordedAt,
		meta,
	)
	if err != nil {
		return Entry{}, err
	}

	entry := Entry{
		CommandID:      strings.TrimSpace(commandID),
		IdempotencyKey: strings.TrimSpace(idempotencyKey),
		TenantID:       strings.TrimSpace(tenantID),
		RegionID:       strings.TrimSpace(regionID),
		DroneID:        strings.TrimSpace(droneID),
		ActorID:        strings.TrimSpace(actorID),
		ActorRole:      strings.TrimSpace(actorRole),
		CommandKind:    strings.TrimSpace(commandKind),
		FencingToken:   fencingToken,
		Status:         strings.TrimSpace(status),
		Reason:         strings.TrimSpace(reason),
		RecordedAt:     recordedAt.UTC(),
		AuditEvent:     ev,
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.entries = append(t.entries, entry)
	return entry, nil
}

func (t *Trail) ListByCommand(commandID string) []Entry {
	cid := strings.TrimSpace(commandID)
	t.mu.RLock()
	defer t.mu.RUnlock()

	var out []Entry
	for _, e := range t.entries {
		if cid == "" || e.CommandID == cid {
			out = append(out, e)
		}
	}
	return out
}

func (t *Trail) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.entries)
}