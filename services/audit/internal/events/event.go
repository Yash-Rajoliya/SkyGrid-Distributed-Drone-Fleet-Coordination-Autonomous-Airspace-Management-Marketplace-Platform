package events

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Category string

const (
	CategoryDecision   Category = "decision"
	CategoryCommand    Category = "command"
	CategoryCompliance Category = "compliance"
)

type AuditEvent struct {
	EventID      string            `json:"event_id"`
	TenantID     string            `json:"tenant_id"`
	RegionID     string            `json:"region_id"`
	ActorID      string            `json:"actor_id"`
	ActorRole    string            `json:"actor_role"`
	Category     Category          `json:"category"`
	Action       string            `json:"action"`
	TargetID     string            `json:"target_id"`
	Outcome      string            `json:"outcome"`
	FencingToken uint64            `json:"fencing_token,omitempty"`
	OccurredAt   time.Time         `json:"occurred_at"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	Checksum     string            `json:"checksum"`
}

func NewAuditEvent(
	eventID string,
	tenantID string,
	regionID string,
	actorID string,
	actorRole string,
	category Category,
	action string,
	targetID string,
	outcome string,
	fencingToken uint64,
	occurredAt time.Time,
	metadata map[string]string,
) (AuditEvent, error) {
	if strings.TrimSpace(eventID) == "" ||
		strings.TrimSpace(tenantID) == "" ||
		strings.TrimSpace(regionID) == "" ||
		strings.TrimSpace(actorID) == "" ||
		strings.TrimSpace(action) == "" ||
		strings.TrimSpace(targetID) == "" ||
		strings.TrimSpace(outcome) == "" {
		return AuditEvent{}, errors.New("event_id, tenant_id, region_id, actor_id, action, target_id, and outcome are required")
	}
	switch category {
	case CategoryDecision, CategoryCommand, CategoryCompliance:
	default:
		return AuditEvent{}, errors.New("unsupported audit event category")
	}
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	metaCopy := make(map[string]string, len(metadata))
	for k, v := range metadata {
		if strings.TrimSpace(k) != "" {
			metaCopy[strings.TrimSpace(k)] = v
		}
	}

	ev := AuditEvent{
		EventID:      strings.TrimSpace(eventID),
		TenantID:     strings.TrimSpace(tenantID),
		RegionID:     strings.TrimSpace(regionID),
		ActorID:      strings.TrimSpace(actorID),
		ActorRole:    strings.TrimSpace(actorRole),
		Category:     category,
		Action:       strings.TrimSpace(action),
		TargetID:     strings.TrimSpace(targetID),
		Outcome:      strings.TrimSpace(outcome),
		FencingToken: fencingToken,
		OccurredAt:   occurredAt.UTC(),
		Metadata:     metaCopy,
	}
	ev.Checksum = ComputeChecksum(ev)
	return ev, nil
}

func ComputeChecksum(ev AuditEvent) string {
	keys := make([]string, 0, len(ev.Metadata))
	for k := range ev.Metadata {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString(strings.Join([]string{
		ev.EventID,
		ev.TenantID,
		ev.RegionID,
		ev.ActorID,
		ev.ActorRole,
		string(ev.Category),
		ev.Action,
		ev.TargetID,
		ev.Outcome,
		fmt.Sprintf("%d", ev.FencingToken),
		fmt.Sprintf("%d", ev.OccurredAt.UTC().UnixNano()),
	}, "|"))
	for _, k := range keys {
		b.WriteString("|")
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(ev.Metadata[k])
	}

	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func VerifyChecksum(ev AuditEvent) bool {
	if strings.TrimSpace(ev.Checksum) == "" {
		return false
	}
	return ComputeChecksum(ev) == ev.Checksum
}