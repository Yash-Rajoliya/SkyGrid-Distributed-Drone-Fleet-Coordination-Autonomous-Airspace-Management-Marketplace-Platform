# Incident Management

## 1. Purpose

Provide a consistent process for detecting, containing, resolving and learning from production incidents.

## 2. Incident Lifecycle

1. Detect and validate the signal.
2. Declare the incident and assign a severity.
3. Assign an incident commander and technical leads.
4. Establish scope, impact and current risk.
5. Contain further impact.
6. Investigate using logs, metrics, traces and audit records.
7. Recover through an approved procedure.
8. Verify service and domain correctness.
9. Communicate resolution and remaining risk.
10. Conduct a post-incident review.

## 3. Command and Coordination

The incident commander coordinates decisions, status and handoffs. Technical leads execute changes within their authority. Safety-sensitive operational decisions are escalated to the designated authority.

## 4. Impact Assessment

Assess affected regions, tenants, fleets, missions, data integrity, command outcomes, safety controls and external dependencies. Distinguish confirmed impact from suspected impact and unknown state.

## 5. Containment

Containment may include restricting new work, disabling optional features, isolating a service or cell, or suspending an affected workflow. Containment must not bypass mandatory safety checks or create competing mission owners.

## 6. Evidence

Preserve relevant event IDs, deployment versions, timestamps, state transitions, command receipts, telemetry provenance and audit records. Protect sensitive data and credentials.

## 7. Recovery

Use the approved rollback, failover or forward-recovery process. Reconcile in-flight commands and missions before resuming operations. Validate both technical health and domain state.

## 8. Communications

Provide concise updates on impact, actions, current risk and next update. Avoid unsupported claims that all operations are safe or restored when evidence is incomplete.

## 9. Post-Incident Review

Identify contributing conditions and systemic causes. Assign corrective actions with owners and deadlines. Avoid focusing solely on individual mistakes when process, design or tooling contributed.

## 10. Closure

Close an incident only when required recovery checks pass, remaining risk is understood and ownership of outstanding work is explicit.