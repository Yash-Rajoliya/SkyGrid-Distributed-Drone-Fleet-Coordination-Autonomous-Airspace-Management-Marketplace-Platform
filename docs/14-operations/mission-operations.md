# Mission Operations

## 1. Purpose

Define the operational handling of mission planning, execution, replanning, pause, recovery, cancellation and completion.

## 2. Operational Ownership

Every active mission has an authoritative owner or a documented state indicating that ownership or recovery is unresolved. Lease expiry alone does not prove that another worker can safely resume physical operations.

## 3. Mission Readiness

Before execution, verify resource assignment, pilot or supervision requirements, airspace and reservation versions, route feasibility, battery constraints, authorization and required safety gates.

## 4. Execution Monitoring

Monitor mission state, command sequence, receipt status, telemetry freshness, route progress, battery and changing constraints. Separate command submission, acceptance, execution and verified outcome.

## 5. Replanning

A changed restriction, weather condition, resource state or route feasibility should trigger impact analysis and a candidate plan. The prior plan remains authoritative until the orchestrator accepts a replacement under the required checks.

## 6. Ambiguous Outcomes

If acknowledgement or telemetry is missing, do not assume the command failed. Reconcile using trusted receipts, telemetry and durable command records. Retain an indeterminate status when evidence is insufficient.

## 7. Recovery

Acquire valid ownership and fencing authority, restore durable state, reconcile in-flight operations, revalidate resources and safety inputs, then resume, replan, cancel or escalate according to policy.

## 8. Human Takeover and Emergency

Follow approved mode-transition and takeover workflows. Confirm the authority and result of takeover before assuming that automated control has ceased.

## 9. Completion

Mark a mission complete only when required completion evidence and domain checks pass. Partial completion, cancellation and failure are distinct terminal outcomes.

## 10. Audit and Review

Retain mission-state history, plan versions, command metadata, authorization decisions, safety outcomes and relevant telemetry provenance according to retention policy.