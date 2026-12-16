
# Disaster Recovery Strategy

## Objective

Recover platform capabilities after a major failure while preserving authoritative data, command integrity, mission ownership, and deterministic safety controls.

## Recovery Tiers

Recovery tiers are assigned by business impact and safety significance. Final service assignments and recovery objectives require approval from the service owner and business continuity authority.

| Tier | Example capabilities | Recovery priority |
|---|---|---|
| Tier 0 | Identity trust, authorization, command safety dependencies | Restore trustworthy control before physical command issuance |
| Tier 1 | Mission ownership, mission state, airspace restrictions, command audit | Recover authoritative state and prevent conflicting execution |
| Tier 2 | Telemetry ingestion, event processing, fleet-state projections | Restore with bounded lag and explicit freshness tracking |
| Tier 3 | Marketplace discovery, analytics, dashboards, historical queries | Recover according to business impact and data rebuild cost |

This is a proposed classification, not a substitute for an approved service criticality register.

## Recovery Patterns

### In-place recovery

Restore failed workloads or data services within the existing region when the region remains trustworthy and its failure domain is understood.

### Regional cell recovery

Recover a cell in place or rebuild it using the approved infrastructure baseline. Preserve cell identity and data ownership boundaries.

### Cross-region recovery

Activate a designated recovery region only after the original owner is fenced or otherwise proven unable to perform conflicting writes and commands.

### Rebuild from durable records

Reconstruct derived state from authoritative databases, durable event logs, snapshots, and historical object storage. Validate event provenance and replay boundaries.

## Data Authority

- PostgreSQL/PostGIS owns authoritative transactional records.
- Kafka provides durable event transport according to configured retention and replication guarantees; it does not replace transactional ownership records.
- Redis stores ephemeral or rebuildable hot state.
- S3 stores configured backups, historical telemetry, and recovery artifacts.
- OpenSearch serves analytics and search projections.

The loss of a projection must not cause it to overwrite newer authoritative state during reconstruction.

## Safety Controls

During recovery:

- Stop or restrict command issuance if authorization or safety dependencies are unavailable.
- Do not assume a drone is stationary, landed, or disconnected merely because telemetry is missing.
- Do not replay a command solely because its acknowledgement was lost.
- Reconcile command receipts, sequence numbers, device acknowledgements, and telemetry.
- Revalidate current airspace, weather, vehicle readiness, and mission policy before resuming a mission.

## Recovery Exit Criteria

Recovery is not complete merely because infrastructure is running. Completion requires data-integrity checks, ownership validation, safety-service readiness, reconciliation of ambiguous operations, and explicit approval to resume affected traffic.
