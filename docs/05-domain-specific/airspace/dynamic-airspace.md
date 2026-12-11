# Dynamic Airspace

## 1. Purpose

Dynamic Airspace handles material changes to airspace conditions after data has been published or a mission has been planned. It ensures that changed restrictions, capacity, corridors, and authoritative corrections trigger timely reassessment.

## 2. Change Sources

- Authorized airspace notices.
- Temporary and emergency restrictions.
- Weather or environmental feeds where approved for the intended use.
- Corridor activation, suspension, or capacity changes.
- Corrections to geometry or altitude data.
- Operator-issued restrictions within authorized scope.
- Changes to the policy used to evaluate operations.

## 3. Update Pipeline

1. Receive a versioned source update.
2. Authenticate the source and validate provenance.
3. Validate schema, geometry, altitude reference, and effective time.
4. Deduplicate and persist the update.
5. Publish a durable change event.
6. Identify affected routes, slots, reservations, and active missions.
7. Reevaluate affected plans using current data.
8. Notify the mission orchestrator of required actions.
9. Record the outcome and audit evidence.

## 4. Impact Analysis

Impact analysis may use spatial indexes and cached route references to narrow candidates. Final decisions must use authoritative data and deterministic rules. A failed or incomplete impact scan must not be interpreted as proof that no missions are affected.

## 5. Response Policy

Depending on severity and operation state, the platform may:
- Mark a planned mission as requiring replanning.
- Suspend new allocations for an affected resource.
- Require a new reservation.
- Notify an operator or assigned pilot.
- Initiate an approved in-flight contingency workflow.

The correct action is defined by the applicable safety policy and operational context, not by an AI model alone.

## 6. Event Ordering and Idempotency

Use stable source event IDs, source versions, and effective-time metadata. Older updates must not overwrite newer accepted versions. Consumers must tolerate duplicate delivery and detect gaps or out-of-order changes.

## 7. Freshness and Degradation

Track source freshness, ingestion delay, event lag, impact-analysis duration, and time to reassessment. When required airspace data cannot be verified as current, block or restrict affected operations according to policy.

## 8. Acceptance Criteria

- Changes are traceable to source and version.
- Affected operations are identified or uncertainty is explicitly surfaced.
- Duplicate and delayed updates do not regress state.
- Active mission response is routed through mission orchestration and safety authority.
- Reassessment does not blindly replay or dispatch physical commands.

## 9. Related Documents

- `temporary-restrictions.md`
- `airspace-zones.md`
- `airspace-reservation.md`
- `airspace-state-machine.md`
- `../../04-distributed-systems/state-reconciliation.md`