# Event Schema Registry

This directory contains the versioned event contracts used by the Drone Fleet Coordination & Airspace Marketplace platform.

The event layer is designed for:

- Kafka-based asynchronous communication
- Regional event processing
- Event-driven mission orchestration
- Telemetry and fleet state propagation
- Autonomous decision processing
- Safety and emergency workflows
- Auditability and deterministic replay
- Idempotent consumers
- Schema evolution and backward compatibility

## Directory Structure

```text
events/
├── README.md
├── schema-registry.yaml
└── schemas/
    ├── drone-state-changed-v1.json
    ├── drone-health-changed-v1.json
    ├── drone-battery-changed-v1.json
    ├── mission-created-v1.json
    ├── mission-assigned-v1.json
    ├── mission-started-v1.json
    ├── mission-paused-v1.json
    ├── mission-completed-v1.json
    ├── mission-failed-v1.json
    ├── airspace-changed-v1.json
    ├── reservation-created-v1.json
    ├── route-generated-v1.json
    ├── route-validated-v1.json
    ├── route-rejected-v1.json
    ├── conflict-detected-v1.json
    ├── conflict-resolved-v1.json
    ├── weather-changed-v1.json
    ├── autonomy-decision-v1.json
    ├── autonomy-escalation-v1.json
    ├── human-takeover-v1.json
    ├── human-resume-v1.json
    ├── emergency-created-v1.json
    ├── fleet-rebalanced-v1.json
    ├── safety-violation-v1.json
    └── safety-shutdown-v1.json

    Event Envelope
Every event follows the same top-level structure:
{
  "eventId": "01J...",
  "eventType": "mission.created",
  "eventVersion": 1,
  "occurredAt": "2026-10-01T10:00:00Z",
  "producer": "mission-service",
  "tenantId": "tenant-123",
  "regionId": "region-ap-south-1",
  "correlationId": "01J...",
  "causationId": "01J...",
  "traceId": "4bf92f3577b34da6a3ce929d0e0e4736",
  "partitionKey": "mission-123",
  "sequence": 42,
  "data": {}
}

Required Envelope Fields
Field	Purpose
eventId	Globally unique event identifier
eventType	Stable event type name
eventVersion	Contract version
occurredAt	Event creation timestamp
producer	Producing service
tenantId	Tenant isolation boundary
regionId	Regional ownership boundary
correlationId	End-to-end workflow correlation
causationId	Immediate event/command that caused the event
traceId	Distributed tracing correlation
partitionKey	Kafka partitioning key
sequence	Producer/resource ordering sequence
data	Event-specific payload


Event Naming
Event names use:
<domain>.<past-tense-action>

Examples:
drone.state.changed
mission.created
mission.assigned
mission.started
mission.completed
conflict.detected
autonomy.decision
human.takeover
safety.shutdown

Partitioning
Recommended Kafka partition keys:
Event Family	Partition Key
Drone events	droneId
Mission events	missionId
Airspace events	regionId or airspaceId
Reservation events	reservationId
Route events	missionId
Conflict events	conflictId
Weather events	regionId
Autonomy events	missionId
Human intervention	missionId
Emergency events	missionId or fleetId
Fleet events	fleetId
Safety events	missionId or droneId


Ordering is guaranteed only within the applicable Kafka partition.
Compatibility Rules
Schema changes must preserve backward compatibility within a major event version.

Allowed changes:
- Adding optional properties
- Adding enum values when consumers safely handle unknown values
- Adding non-required metadata
Breaking changes require a new event version:
mission-created-v1.json
mission-created-v2.json

Breaking changes include:
- Removing fields
- Renaming fields
- Changing field types
- Changing semantic meaning
- Making optional fields mandatory
- Changing identifiers or partitioning semantics
Consumer Requirements
Consumers must:
1. Validate event schema.
2. Treat events as untrusted input.
3. Validate tenant and regional ownership.
4. Implement idempotent processing.
5. Persist processed event identifiers where required.
6. Handle duplicate delivery.
7. Handle out-of-order events where applicable.
8. Reject stale state transitions.
9. Respect sequence numbers.
10. Propagate tracing metadata.
11. Never use Redis-only state as authoritative safety state.
12. Never execute autonomous commands directly from an event without deterministic safety and authorization checks.
Idempotency
eventId is the primary event identity.

Consumers should use:
tenantId + eventId

as the logical deduplication key.

For ordered resources, consumers should additionally validate:
resourceId + sequence

before applying state transitions.
Security
Event payloads must not contain:
- plaintext credentials
- private keys
- access tokens
- session tokens
- unnecessary personal information
- raw authentication secrets
Sensitive data should use references or controlled identifiers.
Autonomy and Safety
Autonomy-related events are informational/control-plane events and do not bypass the deterministic safety architecture.

The authoritative execution pipeline remains:
Autonomous Decision
        |
        v
Policy Evaluation
        |
        v
Safety Validation
        |
        v
Authorization
        |
        v
Command Signing
        |
        v
Drone / Fleet
        |
        v
Telemetry
        |
        v
Outcome Verification

A consumer must never interpret an autonomy.decision event as permission to directly control a drone.
Replay
Events should be retained sufficiently for:
- incident investigation
- mission replay
- autonomous decision analysis
- compliance auditing
- deterministic simulation
- recovery and reconciliation
Replay consumers must distinguish historical replay from live execution and must not accidentally issue live drone commands.
Schema Registry
schema-registry.yaml is the source-of-truth index for the event contracts stored under events/schemas/.

The registry tracks:
- event name
- version
- schema path
- owning domain
- producer
- partition key
- compatibility mode
- lifecycle status