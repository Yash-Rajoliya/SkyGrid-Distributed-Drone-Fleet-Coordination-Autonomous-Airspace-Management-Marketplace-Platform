# Telemetry Data Model

## 1. Purpose

This document defines a normalized telemetry envelope and the major telemetry record families. Telemetry is high-volume, asynchronous, potentially duplicated, delayed, and occasionally malformed. Consumers must preserve source provenance and avoid treating arrival order as physical truth.

## 2. Telemetry Event Envelope

A normalized event should include:

| Field | Meaning |
|---|---|
| `event_id` | Stable identifier for deduplication |
| `event_type` | Versioned semantic type |
| `schema_version` | Payload contract version |
| `drone_id` | Source drone identity |
| `tenant_id` | Tenant scope where applicable |
| `region_id` | Assigned processing/ownership region |
| `flight_session_id` | Flight/session reference when known |
| `mission_id` | Mission reference when known |
| `source_sequence` | Source-monotonic sequence where supported |
| `event_time` | Source observation time |
| `ingested_at` | Platform receive time |
| `processed_at` | Processing completion time |
| `clock_quality` | Source time-quality or uncertainty metadata |
| `correlation_id` | Workflow correlation |
| `payload` | Versioned typed telemetry data |
| `quality_flags` | Validation and quality annotations |

## 3. Telemetry Families

- Position and motion.
- Battery and energy state.
- Flight-controller health.
- Connectivity and signal quality.
- Payload and sensor status.
- Navigation and localization quality.
- Safety and emergency indicators.
- Command receipt and outcome.
- Environmental observations.
- Diagnostic and fault events.

Separate safety-relevant event types from general diagnostics and define stricter validation for them.

## 4. Ordering and Deduplication

Use a stable event identity plus source sequence where available. Deduplication should be scoped by source and event identity, not by timestamp alone. A repeated event ID with a conflicting payload should be quarantined or flagged rather than silently accepted.

Kafka ordering is guaranteed only within a partition. Partitioning by drone or another chosen entity key can preserve per-entity ingestion order, but it cannot establish a universal order across drones or regions.

## 5. Late and Out-of-Order Data

Track event-time and ingestion-time separately. Consumers may maintain bounded event-time windows for analytics, but late-data policy must be explicit. Safety decisions require a freshness check and must not use old telemetry merely because it arrived last.

## 6. Validation and Quality

Validate schema, units, coordinate bounds, timestamp plausibility, sequence behavior, identity, and permitted event types. Invalid events should be quarantined with reason codes and protected raw evidence where retention policy permits.

## 7. Storage Strategy

- Kafka carries validated event streams within configured retention.
- Redis stores selected latest-state projections.
- S3 retains historical raw and curated records.
- OpenSearch indexes selected searchable projections.
- PostgreSQL stores durable metadata, mission associations, and safety-relevant transactional records.

Not every telemetry event must be synchronously written to every store.

## 8. Privacy and Security

Apply data classification to location, operator, and payload metadata. Use role-scoped access, encryption, field minimization, and retention rules. Exported telemetry must preserve provenance and include redaction metadata where applicable.

## 9. Related Documents

- `hot-state-model.md`
- `historical-flight-data.md`
- `data-partitioning.md`
- `data-retention.md`
- `../04-distributed-systems/command-ordering.md`