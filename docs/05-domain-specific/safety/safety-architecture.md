# Safety Architecture

## 1. Purpose

The Safety domain defines the mandatory controls that determine whether a proposed drone operation, route, state transition, or command is permitted to proceed.

Safety is an independent enforcement boundary. Marketplace decisions, mission priorities, optimization results, and AI recommendations cannot override safety decisions.

## 2. Design Principles

- **Fail closed for safety-critical uncertainty:** missing, invalid, stale, or contradictory inputs trigger the configured conservative response.
- **Deterministic enforcement:** mandatory rules use explicit, versioned policies and validated inputs.
- **Defense in depth:** planning, mission activation, command dispatch, and vehicle-level protections provide separate control layers.
- **Explicit authority:** only authorized components may approve or release commands.
- **Traceable decisions:** every safety decision records its inputs, policy version, result, and reason.
- **Continuous reassessment:** safety is evaluated throughout execution, not only at planning time.
- **Bounded autonomy:** autonomous decisions remain within approved operational limits.

## 3. Architecture

The safety architecture contains:

1. **Safety policy registry:** versioned limits, rule definitions, and jurisdiction-specific policy references.
2. **Safety evaluation engine:** evaluates candidate routes, operations, state transitions, and commands.
3. **Input validation layer:** checks timestamps, units, coordinate references, provenance, and freshness.
4. **Conflict and separation interface:** consumes validated traffic and trajectory assessments.
5. **Environmental safety interface:** consumes weather and other operational hazard data.
6. **Command safety gate:** validates command identity, authorization, sequence, expiry, route binding, and applicable safety conditions.
7. **Emergency safety controller:** invokes approved emergency procedures when ordinary operation is no longer appropriate.
8. **Audit and evidence pipeline:** preserves decisions and relevant source references.

## 4. Mandatory Evaluation

A safety decision may evaluate:

- Drone identity, health, and capabilities.
- Mission authorization and operating mode.
- Route and mission versions.
- Airspace restrictions and geofence rules.
- Altitude limits and reference datum.
- Predicted traffic separation.
- Battery reserve and recovery feasibility.
- Weather and environmental limits.
- Command sequence, expiry, and authorization.
- Emergency state and takeover requirements.

The exact rules depend on jurisdiction, vehicle, operation, and approved policy configuration.

## 5. Decision Contract

Each evaluation returns a structured result containing:

- Decision ID and correlation ID.
- Subject type and identifier.
- Mission, route, and command versions where applicable.
- Evaluated policy and rule-set versions.
- Input snapshot references and freshness.
- Decision: `ALLOW`, `DENY`, `REQUIRES_APPROVAL`, or `INDETERMINATE`.
- Rule outcomes and reason codes.
- Evaluation time and validity conditions.

`INDETERMINATE` is not equivalent to `ALLOW`. A caller must apply the documented safe response.

## 6. Separation of Responsibilities

The planner proposes a candidate. The safety engine evaluates mandatory constraints. The authorization service determines whether the actor may perform the operation. The command pipeline enforces sequencing and dispatch controls.

These responsibilities may be implemented in separate services or modules, but their authority boundaries must remain explicit and independently testable.

## 7. Data and Availability

Safety decisions must identify the authoritative regional data used. A cached or replicated projection may support candidate discovery but cannot silently substitute for required authoritative state.

If a required dependency is unavailable, the platform must apply a rule-specific fallback: reject a new operation, hold a candidate, require human review, or invoke an approved emergency procedure. It must not treat a timeout as evidence that a safety condition passed.

## 8. Observability

Record decision latency, rejection reasons, indeterminate decisions, stale-input detections, policy versions, safety-gate failures, emergency transitions, and command rejections.

Audit records must be access-controlled, integrity-protected, and retained according to applicable policy.

## 9. Testing and Acceptance

Test rule boundaries, missing inputs, stale state, conflicting versions, concurrent decisions, regional failover, replay, emergency preemption, and command retries.

Acceptance requires that no optimization, AI, or mission workflow can bypass mandatory safety enforcement and that safety outcomes can be reconstructed from retained evidence.