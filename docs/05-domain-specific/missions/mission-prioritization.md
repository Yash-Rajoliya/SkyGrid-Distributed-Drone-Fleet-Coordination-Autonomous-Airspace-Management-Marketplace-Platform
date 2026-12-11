# Mission Prioritization

## 1. Purpose

Order mission work when demand exceeds immediately available planning, resource, or execution capacity.

## 2. Priority Inputs

Approved inputs may include:
- Explicit customer or contract priority.
- Mission deadline and service window.
- Emergency classification.
- Operational feasibility.
- Resource requirements and locality.
- Age of the waiting request.
- Tenant quotas and fairness rules.

Only authenticated and policy-approved sources may assign elevated priority.

## 3. Priority Classes

A deployment may define emergency, critical, high, normal, and deferred classes. Names alone do not define behavior; each class must specify admission, scheduling, preemption, and resource-allocation rules.

Emergency priority does not grant permission to violate safety or legal constraints.

## 4. Scheduling Policy

Combine priority with deadline, aging, fairness, and feasibility. Prevent a continuous stream of high-priority requests from starving all lower-priority work unless the governing policy explicitly permits it.

## 5. Preemption

Preemption is a separate decision from queue ordering. An active mission may only be interrupted or replaced through an authorized transition and safe operational procedure.

Do not preempt physical execution merely because a higher-priority mission arrives.

## 6. Priority Changes

Record the actor, reason, previous priority, new priority, and policy version. Recalculate queue position using deterministic rules.

## 7. Abuse Prevention

Apply authorization, quotas, audit, and anomaly detection to prevent customers from escalating priorities without permission.

## 8. Observability

Measure wait time by priority, deadline misses, starvation indicators, preemption requests, queue age, and resource utilization.

## 9. Acceptance Criteria

- Priority ordering is deterministic for equivalent inputs.
- Priority changes are authorized and auditable.
- Safety and eligibility constraints remain mandatory.
- Fairness and starvation behavior are tested under sustained load.