
---
name: Architecture change
about: Propose a material change to platform architecture or a system contract
title: "[ARCH] "
labels: ["architecture", "needs-review"]
assignees: []
---

## Context and problem
Describe the architectural constraint, failure mode, or opportunity.

## Proposed decision
State the proposed change and its scope.

## Current architecture
Describe the affected components, data ownership, and communication paths.

## Proposed architecture
Include a diagram where useful. Mermaid is preferred for source-controlled diagrams.

## Alternatives and trade-offs
For each alternative, discuss:
- Reliability and fault isolation
- Latency and throughput
- Consistency and data ownership
- Operational complexity and cost
- Security and privacy
- Migration and reversibility

## Contracts and data
- API / gRPC changes:
- Event schema changes:
- Database migration:
- Compatibility and versioning:
- Idempotency, ordering, and replay implications:

## Regional and scale implications
Explain regional ownership, sharding, failover, leases, and fencing where applicable.

## Safety impact
- Does this change any flight-command or mission-execution path?
- Can an autonomy output influence an action without deterministic safety validation?
- How are human takeover and emergency preemption preserved?
- What happens when dependencies or validation become unavailable?
- Which regression tests and safety reviewers are required?

## Migration and rollout
Describe migration phases, feature flags, rollback constraints, and recovery procedures.

## Observability
List new metrics, logs, traces, alerts, and dashboards.

## Decision record
- [ ] An ADR is required
- [ ] Existing ADR needs updating
- [ ] No ADR needed (explain why)

## Reviewers
Identify platform, security, data, and safety reviewers as applicable.
