# Event-Driven Architecture

## Purpose

This directory defines the event-driven architecture used by the Drone Fleet Coordination & Airspace Marketplace platform. It establishes how services publish, transport, validate, consume, retain, replay, and secure domain events across regional cells.

The design supports fleet management, mission orchestration, airspace updates, telemetry processing, marketplace workflows, safety monitoring, and operational recovery without requiring every service to synchronously call every other service.

## Scope

This documentation covers:

- Event architecture and service integration boundaries.
- Standard event envelopes and domain event catalogs.
- Schema registration, compatibility, and evolution.
- Kafka topic design, partitioning, and ordering.
- Delivery guarantees, transactional outbox, and consumer idempotency.
- Retry handling, dead-letter queues, and event replay.
- Retention, security, and auditability.

## Documents

| File | Responsibility |
|---|---|
| `event-driven-architecture.md` | Architecture principles, components, and boundaries |
| `event-envelope.md` | Standard event metadata and payload conventions |
| `event-catalog.md` | Canonical domain event inventory and ownership |
| `schema-registry.md` | Schema publication, validation, and retrieval |
| `schema-evolution.md` | Compatibility and safe schema changes |
| `topic-design.md` | Topic naming, ownership, and lifecycle |
| `partitioning-and-ordering.md` | Partition keys, ordering guarantees, and sequencing |
| `event-delivery-guarantees.md` | Delivery semantics and failure behavior |
| `transactional-outbox.md` | Reliable publication from transactional data changes |
| `consumer-idempotency.md` | Duplicate detection and safe consumer effects |
| `dead-letter-queues.md` | Poison-message isolation and remediation |
| `event-replay.md` | Controlled historical event reprocessing |
| `event-retention.md` | Retention, archival, and deletion requirements |
| `event-security.md` | Producer identity, access controls, encryption, and sensitive data |

## Architectural principles

1. **Domain ownership:** Each event has an owning domain and an authoritative producer.
2. **Durable state first:** PostgreSQL remains authoritative for transactional control-plane state. Kafka is the event transport and retained event log, not a universal replacement for the system of record.
3. **At-least-once by default:** Consumers must tolerate duplicate delivery.
4. **Explicit ordering scope:** Ordering is guaranteed only within the relevant partition and key, not globally across the platform.
5. **Schema governance:** Producers and consumers use registered, versioned schemas and documented compatibility rules.
6. **Regional locality:** Regional events remain within their intended regional boundary unless a defined cross-region contract permits publication.
7. **Safe replay:** Replaying an event does not authorize replaying a physical command.
8. **Independent safety:** Event infrastructure failure must not disable independent deterministic safety enforcement.

## Relationship to workflows

Events report facts such as `MissionAssigned`, `AirspaceRestrictionUpdated`, or `TelemetryReceived`. Workflow engines consume those facts and coordinate subsequent transitions. Commands represent requested actions and must be distinguished from events that report completed or observed actions.

## Related documentation

- `docs/03-data/`
- `docs/04-distributed-systems/`
- `docs/05-domain-specific/`
- `docs/09-reliability-and-resilience/`
- `docs/10-observability/`
- `docs/16-workflows-and-state-machines/`

## Implementation status

This documentation defines intended architecture and contracts. Listed technologies, throughput expectations, and reliability objectives are design inputs or targets unless verified by implementation evidence and production measurements.