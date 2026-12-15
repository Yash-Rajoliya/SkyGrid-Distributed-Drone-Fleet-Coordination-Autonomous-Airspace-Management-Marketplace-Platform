# Change Management

## 1. Purpose

Control changes to application code, infrastructure, configuration, policies, schemas and operational procedures.

## 2. Change Record

Record the reason, scope, affected services and regions, owner, risk assessment, dependencies, validation plan, maintenance constraints and recovery plan.

## 3. Change Classes

- Standard, preapproved low-risk change.
- Normal reviewed change.
- High-risk or safety-sensitive change.
- Emergency change.

Classification criteria and required approvals must be defined by organizational policy.

## 4. Pre-Change Review

Evaluate compatibility, expected impact, capacity, security, safety invariants, monitoring, migration duration and rollback feasibility. Identify any nonreversible side effects.

## 5. Execution

Use version-controlled artifacts and approved deployment identities. Confirm preconditions, record execution, monitor the change and stop when abort criteria are met.

## 6. Safety and Operational Changes

Changes to autonomy policy, command behavior, airspace constraints, emergency workflows or signing controls require domain-appropriate review and regression evidence.

## 7. Emergency Changes

An emergency change may use an expedited approval path, but it still needs traceability, minimal scope, verification and retrospective review.

## 8. Change Collision

Coordinate changes to shared dependencies and regional cells. Avoid overlapping changes that make cause and effect difficult to distinguish or increase combined risk.

## 9. Post-Change Verification

Verify technical health, domain correctness, mission ownership, event lag, audit evidence and any relevant business outcomes.

## 10. Learning

Review failed changes and repeated manual procedures. Improve automated validation, deployment controls and documentation.