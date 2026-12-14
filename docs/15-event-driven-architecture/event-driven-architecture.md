# Event-Driven Architecture

## 1. Purpose

The platform uses event-driven communication to decouple domain services, distribute state changes, support near-real-time processing, and preserve a recoverable record of important system activity.

The architecture must support high-volume telemetry alongside lower-volume but safety- and business-critical events. These workloads have different retention, ordering, access, and latency requirements and must not be treated as interchangeable.

## 2. Logical architecture

The principal components are:

- **Domain services:** Own business rules and authoritative transactional state.
- **Transactional outbox:** Records publishable events in the same database transaction as the state change that produces them.
- **Event publisher:** Reads committed outbox records and publishes events to Kafka.
- **Schema registry:** Stores approved event schemas and compatibility metadata.
- **Kafka:** Provides partitioned event transport and retention within configured topic policies.
- **Consumers:** Validate events, deduplicate processing, update projections, or trigger workflows.
- **Retry and dead-letter handling:** Isolates transient failures and messages that cannot be processed normally.
- **Archive and replay tooling:** Supports approved reprocessing from retained events or archived data.
- **Observability:** Tracks publication delay, consumer lag, processing failures, schema errors, and replay activity.

## 3. Event categories

| Category | Examples | Primary concern |
|---|---|---|
| Control-plane domain events | `MissionAssigned`, `FleetReadinessChanged` | State correctness and ownership |
| Airspace events | `RestrictionPublished`, `ReservationExpired` | Freshness, provenance, effective time |
| Telemetry events | `TelemetryReceived`, `BatteryStateObserved` | Throughput, ordering, timestamps, validity |
| Marketplace events | `ReservationConfirmed`, `PaymentAuthorized` | Idempotency and business reconciliation |
| Operational events | `CellHealthChanged`, `ConsumerLagThresholdCrossed` | Diagnosis and controlled response |
| Audit events | `AuthorizationDecisionRecorded` | Integrity, access control, retention |

The names are illustrative contracts. The canonical catalog must identify the actual producer, schema, owner, and lifecycle for every implemented event.

## 4. Publish path

1. A domain service validates the requested state transition.
2. It commits authoritative state and an outbox record atomically when both reside in the same transactional database.
3. An outbox publisher reads committed records and publishes events.
4. The publisher marks publication progress only after receiving the configured broker acknowledgement.
5. Consumers validate the envelope and schema before business processing.
6. Consumers use idempotency controls before committing side effects.
7. Failures follow bounded retry and dead-letter policies.

A publisher crash after broker acceptance but before recording publication progress may cause duplicate publication. This is expected and must be handled by consumer idempotency.

## 5. Regional boundaries

Each regional cell owns its regional operational state and its event-processing responsibilities. A regional event must not be interpreted as globally authoritative merely because another region can read it.

Cross-region event replication is explicit and selective. Replicated events preserve source region, source sequence where applicable, original event ID, and provenance. A replicated event is not permission to mutate another region's authoritative state without an explicit ownership and conflict-resolution contract.

## 6. Delivery and ordering

Kafka partition ordering applies within a partition. Events concerning a single aggregate should normally use a stable aggregate key, such as `mission_id` or `drone_id`, when per-aggregate ordering is required.

Ordering across multiple partitions, topics, or regions is not implicit. Consumers must validate aggregate versions, sequence numbers, effective timestamps, and ownership epochs when these fields are part of the contract.

## 7. Events versus commands

- A **command** asks an authorized component to attempt an action.
- An **event** states that a defined fact occurred or was observed.
- A **query** requests information without expressing a state-changing intent.

`MissionExecutionRequested` is not equivalent to `MissionExecutionStarted`. A command accepted by a service is not proof that a drone executed it.

Physical command execution uses the dedicated command-safety pipeline: authorization, deterministic safety validation, sequence and expiry checks, signing, trusted delivery, and outcome verification. Events may report the resulting state but cannot replace these gates.

## 8. Failure isolation

The architecture must handle:

- Broker or network unavailability.
- Duplicate publication and delivery.
- Consumer crashes and offset-commit failures.
- Invalid or incompatible schemas.
- Poison messages.
- Consumer lag and overloaded downstream dependencies.
- Regional connectivity loss.
- Retention expiry and incomplete replay history.

Buffers must be bounded. Critical event paths must have explicit overload behavior rather than unlimited accumulation.

## 9. Observability

At minimum, monitor:

- Outbox age and pending-record count.
- Publication attempts, failures, and latency.
- Consumer lag by group and partition.
- Processing latency and failure rate.
- Retry and dead-letter volume.
- Schema compatibility failures.
- Replay scope, progress, and result.
- Broker capacity, storage, and partition health.

Metrics must avoid unbounded cardinality from mission, drone, or event identifiers. Such identifiers belong in structured logs and traces where policy permits.

## 10. Design constraints

- Do not assume exactly-once business effects across independent systems.
- Do not use Kafka ordering as a substitute for domain-level state validation.
- Do not publish secrets or unnecessary personal data in event payloads.
- Do not treat a stale event as current state without freshness checks.
- Do not blindly replay physical commands during event recovery.
- Do not let AI-generated recommendations bypass deterministic safety or authorization.

## 11. Acceptance criteria

An implementation conforms to this design when event ownership, schemas, topic policies, producer identities, consumer idempotency, retry behavior, retention, replay permissions, and operational alerts are documented and tested for each critical event flow.