# Logical Data Model

## 1. Purpose

The logical data model translates the domain model into relational and event-oriented structures without binding every field to a database-specific type.

## 2. Logical Entity Groups

| Group | Principal entities | Integrity boundary |
|---|---|---|
| Identity | organizations, users, service principals, role bindings | Identity service |
| Fleet | drones, fleets, memberships, capabilities | Fleet service |
| Airspace | volumes, restrictions, reservations, weather references | Airspace service |
| Marketplace | listings, reservations, quotes, settlements | Marketplace service |
| Mission | missions, route plans, waypoints, assignments, transitions | Mission orchestrator |
| Command and safety | commands, receipts, outcomes, decisions, emergency actions | Command/safety authority |
| Telemetry | event envelopes, flight sessions, quality issues, anomaly references | Telemetry pipeline |
| Archive | archive manifests, object metadata, checksums, retention class | Data lifecycle pipeline |
| Analytics | indexed documents and aggregates | Projection/analytics services |

## 3. Common Logical Attributes

Where applicable, entities should expose:

- Stable primary identifier.
- Tenant or organization identifier.
- Owner region and cell.
- Lifecycle status.
- Entity version.
- Creation and last-update timestamps.
- Correlation and causation identifiers for workflow-driven records.
- Data classification and retention class.
- Source-system reference for imported records.

Do not add these fields mechanically to every table. For example, immutable event rows may not require mutable `updated_at`, and global identity records may not belong to a regional cell.

## 4. Relational Integrity

Use primary keys for entity identity and foreign keys within service-owned schemas where practical. Cross-service relationships use stable IDs and validated API/event contracts rather than cross-service foreign keys.

Recommended uniqueness constraints include:

- Organization-scoped external drone registration identifiers.
- Organization-scoped idempotency keys within a defined operation and retention window.
- Mission transition sequence per mission.
- Command sequence within its defined mission or control authority scope.
- Archive manifest identity and object version.
- Event identity within its declared producer namespace.

The uniqueness scope must be explicit. A globally unique-looking UUID does not eliminate the need to define idempotency semantics.

## 5. Relationship and Cardinality Rules

- A fleet may contain many drones over time.
- A drone may change fleet membership; historical membership should not be overwritten when auditability is required.
- A mission may have multiple route-plan versions, but only an approved version is eligible for execution.
- A mission may have multiple assignments over its lifecycle; the active assignment must be unambiguous.
- A command may have multiple delivery attempts but only one stable command identity and sequence.
- A telemetry event may refer to a mission, but telemetry must remain ingestible when mission metadata is temporarily unavailable.
- One archive manifest may reference one or more objects depending on the chosen object-layout strategy; the mapping must remain verifiable.

## 6. Event Envelope

A normalized event envelope should contain fields equivalent to:

```json
{
  "event_id": "stable-event-id",
  "event_type": "telemetry.position.observed",
  "schema_version": 1,
  "producer": "telemetry-gateway",
  "tenant_id": "tenant-id",
  "region_id": "region-id",
  "entity_id": "drone-id",
  "event_time": "2026-10-10T10:15:30Z",
  "ingested_at": "2026-10-10T10:15:31Z",
  "correlation_id": "workflow-id",
  "causation_id": "source-event-id",
  "sequence": 4812,
  "payload": {}
}
```

The example is illustrative. Exact schemas must be versioned in the platform's schema registry and must not expose sensitive data unnecessarily.

## 7. Temporal and Spatial Semantics

Spatial records must specify coordinate reference system, altitude reference, units, and validation rules. Time windows used for reservations or conflicts should use normalized UTC timestamps and explicit interval semantics, typically half-open intervals `[start, end)` to avoid ambiguous adjacent boundaries.

Telemetry ordering must not rely on event timestamps alone. Use source sequence, source identity, and clock-quality metadata where available.

## 8. Schema Evolution

Prefer additive, backward-compatible changes. For incompatible changes, introduce a new schema version and a migration or dual-read/dual-write transition plan. Consumers must reject or quarantine unsupported critical command and safety schemas rather than silently interpreting them.

## 9. Related Documents

- `domain-data-model.md`
- `physical-data-model.md`
- `data-consistency-boundaries.md`
- `../04-distributed-systems/exactly-once-vs-at-least-once.md`