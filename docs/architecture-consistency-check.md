
# Architecture Consistency Check

## 1. Purpose

This document defines invariants used to review architecture documentation, implementation changes, and cross-service integration. Any deviation must be intentional, documented, and approved by the relevant architecture and domain owners.

## 2. Platform invariants

### AC-001: Control-plane and data-plane separation

Global control-plane services manage platform-wide configuration, identity policies, tenant administration, and regional coordination. Regional data-plane services execute region-owned mission, airspace, telemetry, and operational workflows.

A global control-plane outage must not automatically imply that all safe, already-authorized regional operations must stop. Each operation must follow its documented offline and degraded-mode policy.

### AC-002: Regional authority

Each region-owned resource has a single authoritative owner at a given time. Cross-region workflows use explicit handoff, ownership transfer, or replicated read models; they do not assume simultaneous write authority.

### AC-003: Cell isolation

A regional cell must have bounded resource usage and failure impact. Cell-to-cell communication must not become a hidden synchronous dependency for every local mission transition.

### AC-004: PostgreSQL system of record

PostgreSQL is the authoritative transactional store for domain records assigned to it. Redis caches, Kafka topics, OpenSearch indexes, and S3 datasets must not silently become competing authorities for those records.

### AC-005: Spatial integrity

Spatial operations must account for coordinate reference systems, geometry validity, altitude reference, time validity, and jurisdiction-specific restrictions. A geometric route result alone does not prove that a flight is authorized or safe.

### AC-006: Event delivery semantics

Kafka consumers must tolerate redelivery. State-changing handlers require idempotency or deduplication appropriate to their domain. A successful publish is not equivalent to successful downstream processing.

### AC-007: Ownership leases and fencing

Where mission or shard ownership uses leases, writes and commands must be protected against stale owners. A lease expiration alone is not sufficient to prevent an old owner from acting; fencing tokens or an equivalent monotonic ownership mechanism are required.

### AC-008: Command integrity

Commands must be authenticated, authorized, integrity-protected, time-bounded, and sequence-checked as required by the command protocol. Retries must not unintentionally execute a stale or duplicated physical action.

### AC-009: Deterministic safety authority

AI and optimization components may propose routes, assignments, and decisions. A deterministic safety authority must validate applicable constraints before executable commands are authorized.

### AC-010: Human takeover and emergency preemption

Human takeover and emergency behavior must have explicit priority and race-resolution rules. A lower-priority AI task must not overwrite an accepted takeover or emergency state.

### AC-011: Explicit operating modes

Human-controlled, assisted, semi-autonomous, supervised-autonomy, and fully autonomous modes must have documented capabilities, prerequisites, transition rules, and failure behavior. The system must not infer permission for a more autonomous mode merely because a model is available.

### AC-012: Auditable transitions

Important domain state transitions, authorization decisions, command issuance, takeover actions, and safety denials must produce sufficient audit evidence to reconstruct what happened, subject to privacy and retention controls.

### AC-013: Bounded retries

Retries must be bounded and use timeouts, backoff, jitter, and retry classification. Non-idempotent operations must not be retried blindly.

### AC-014: Failure containment

Service failures must be handled through defined timeouts, circuit breakers, backpressure, load shedding, or safe degradation. An optional AI or analytics dependency must not silently become a mandatory dependency of a safety-critical control path.

### AC-015: Measured scale

Throughput, latency, concurrency, availability, and recovery figures are targets until validated by reproducible tests. Documentation must not represent design estimates as observed results.

## 3. Cross-document review checklist

Before merging a material design change, verify:

- [ ] Service responsibilities do not overlap ambiguously.
- [ ] Each persistent entity has an identified authoritative owner.
- [ ] APIs and events agree on entity identifiers and state semantics.
- [ ] State-machine transitions have defined actors and guards.
- [ ] Retries and duplicate deliveries are addressed.
- [ ] Regional ownership and cross-region handoff are explicit.
- [ ] AI outputs pass policy and safety gates.
- [ ] Human takeover and emergency preemption cannot be silently overridden.
- [ ] Configuration defaults and security-sensitive values are documented.
- [ ] Observability signals exist for success, failure, latency, and safety denial.
- [ ] Tests cover expected paths and relevant failure paths.
- [ ] Capacity and reliability claims identify their evidence or remain labeled targets.
- [ ] Related catalogs, diagrams, and traceability matrices are updated.

## 4. Handling deviations

A deviation must identify:

1. The invariant affected.
2. The reason the invariant cannot be followed.
3. The services, data, and operating modes affected.
4. The risk and failure scenarios introduced.
5. Compensating controls.
6. The approving owner and review date.
7. The conditions under which the deviation will be removed.

A deviation must never authorize bypassing mandatory safety or legal constraints.

## 5. Review outcomes

- **Pass:** no unresolved inconsistency was found.
- **Pass with actions:** no blocking violation remains, but tracked follow-up work exists.
- **Fail:** a material inconsistency, safety gap, or ownership ambiguity blocks approval.
- **Not assessed:** insufficient design or implementation evidence is available.

Review results must state the scope assessed; they must not imply that the entire platform was validated when only selected documents were reviewed.
