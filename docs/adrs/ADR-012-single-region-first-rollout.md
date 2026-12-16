
# ADR-012: Single-Region-First Rollout

- **Status:** Accepted
- **Decision type:** Delivery strategy and rollout sequencing

## Context

The target architecture supports multiple regional cells, but launching multiple production regions simultaneously increases operational complexity. It multiplies deployment surfaces, data ownership concerns, failover paths, observability requirements, and the number of failure scenarios that must be validated.

The platform must validate its end-to-end mission and safety boundaries before scaling its operational footprint.

## Decision

Roll out in stages, beginning with one approved deployment region and a deliberately limited operational scope.

The first region must validate the complete critical path: identity, fleet eligibility, airspace and resource reservation, planning, deterministic safety evaluation, command authorization and signing, telemetry ingestion, reconciliation, audit, and recovery.

Design interfaces and data ownership for future regional cells from the beginning, but do not claim multi-region readiness until cross-region ownership, fencing, handoff, data locality, and disaster recovery have been implemented and tested.

Expansion to additional regions requires a documented readiness review and explicit approval.

## Alternatives Considered

1. **Launch multiple regions simultaneously:** Speeds geographic coverage but increases operational and diagnostic complexity before the system is proven.
2. **Build a single-region architecture without regional boundaries:** Simpler initially, but risks costly redesign when isolation and regional ownership become necessary.
3. **Deploy every service to every region before validating the critical path:** Creates cost and operational overhead without proving end-to-end behavior.

## Consequences

### Positive

- Reduces initial operational surface area.
- Allows focused validation of safety and mission lifecycle workflows.
- Establishes measurable readiness gates before regional expansion.
- Encourages architecture that separates global governance from regional execution.

### Negative and Risks

- Initial geographic coverage is limited.
- A single region has a larger initial failure domain.
- Future regional expansion still requires real implementation and testing; architectural diagrams alone are insufficient.

## Rollout Gates

Before enabling operational missions in the initial region:

- Required security, safety, operational, and jurisdictional approvals are documented.
- Critical workflows pass integration and simulation testing.
- Backup restoration, incident response, and recovery procedures are exercised.
- Capacity and overload behavior are tested for the approved operating scope.
- Monitoring, alerting, audit retention, and on-call ownership are established.

Before adding another region:

- Regional ownership and fencing are demonstrated under partition and failover scenarios.
- Cross-region handoff and ambiguous command reconciliation are tested.
- Data residency, identity, policy distribution, and regional dependencies are reviewed.
- Regional recovery and failback are exercised.

## Consequences for Documentation

Capacity numbers are planning targets until validated by benchmarks. RTO/RPO and service-level objectives must be approved for the actual deployment; this ADR does not establish numerical guarantees.

## Review Triggers

Reassess after the initial region meets readiness criteria or if business, regulatory, or availability requirements demand a different rollout sequence.

## Related Decisions

- ADR-001: AWS as Primary Cloud
- ADR-008: Regional-Cell Architecture
