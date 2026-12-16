# Workflow Persistence

## 1. Purpose

Workflow persistence stores execution state and history so processes can recover after worker crashes, deployments, broker outages, or regional disruptions.

A workflow must not depend on volatile process memory for correctness.

## 2. Persisted information

Depending on the workflow engine, persist:

- Workflow instance ID and business correlation keys.
- Workflow definition name and version.
- Current engine state and domain step.
- Transition history and state version.
- Activity input references, attempts, and outcomes.
- Timer deadlines and generation identifiers.
- Accepted signals and deduplication keys.
- Retry metadata.
- Compensation progress.
- External-effect intent and reconciliation status.
- Ownership epoch or fencing context where relevant.
- Audit and correlation metadata.

Sensitive or large payloads may be stored by reference with access-controlled retention.

## 3. Atomicity boundaries

A workflow state update and its history record should be committed atomically within the workflow store when supported. Domain state changes remain within the owning domain's transactional boundary.

Cross-database atomicity must not be assumed. Use outbox/inbox patterns, idempotent activities, durable effect ledgers, and reconciliation across service boundaries.

## 4. Event history and snapshots

An append-only history can support debugging and reconstruction. Snapshots may reduce recovery time but must be verifiable against the history and definition version.

History compaction or deletion must preserve the evidence and state required for supported recovery, audit, and legal obligations.

## 5. Concurrency

Use optimistic versioning or locking to ensure two workers cannot advance the same workflow inconsistently. Lease-based worker assignment must be paired with fencing or equivalent authoritative checks when stale workers could mutate protected state.

## 6. Recovery after restart

1. Load the durable workflow record and definition version.
2. Validate workflow state and version.
3. Rebuild timers and pending activity scheduling.
4. Inspect incomplete external-effect records.
5. Reconcile uncertain results.
6. Validate domain ownership and invariants.
7. Resume only from a safe, supported checkpoint.

## 7. Backup and disaster recovery

Define recovery objectives and backup policies for workflow state and history. Test restoration with associated schemas, encryption keys, and referenced payloads. A restored workflow database must not be assumed to reflect the current physical state of drones or external providers.

## 8. Observability and governance

Monitor storage growth, write latency, history backlog, corrupt or incompatible records, and recovery duration. Restrict access to workflow histories that contain operational or personal data.

## 9. Acceptance criteria

Demonstrate durable restart, concurrent-worker protection, timer restoration, version-aware recovery, external-effect reconciliation, backup restoration, and history retention.