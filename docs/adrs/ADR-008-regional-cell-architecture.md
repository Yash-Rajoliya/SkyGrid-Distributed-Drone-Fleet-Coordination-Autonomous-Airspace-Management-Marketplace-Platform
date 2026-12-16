
# ADR-008: Regional-Cell Architecture

- **Status:** Accepted
- **Decision type:** Distributed architecture and failure isolation

## Context

Drone missions depend on regional airspace, resource availability, communication paths, and operational policy. A single globally coupled execution plane can create broad failure domains and make local decision-making depend on long-distance connectivity.

The platform must also support regional data ownership, controlled mission handoff, and recovery without permitting two cells to command the same mission concurrently.

## Decision

Use a global control plane with independently operated regional cells.

The global plane provides shared identity and organization metadata, policy distribution, service discovery, placement, governance, and fleet-wide administrative visibility. Each regional cell owns the authoritative state and runtime execution for missions assigned to its region.

Regional cells contain the services and data required for their approved local operational scope. Cross-region handoff is an explicit protocol, not a routing-only operation.

Mission ownership changes require durable handoff state, exclusive ownership, leases or equivalent fencing, monotonically advancing fencing epochs, reconciliation of pending commands, and revalidation before execution resumes.

Global control-plane unavailability should not automatically disable every already-authorized regional operation; the behavior must be explicitly defined by policy, cached configuration validity, and safety constraints.

## Alternatives Considered

1. **One global execution plane:** Simplifies some global coordination but increases latency and the potential blast radius of failures.
2. **Completely independent regional deployments:** Improves isolation but duplicates global governance and complicates identity, policy distribution, and fleet-wide administration.
3. **Active-active global ownership of the same mission:** Rejected without a proven consistency and fencing mechanism because concurrent authority can produce conflicting commands.

## Consequences

### Positive

- Limits many failures to a regional cell.
- Supports local operational decisions and regional data ownership.
- Allows staged deployment and region-specific scaling.
- Makes regional recovery and mission handoff explicit.

### Negative and Risks

- Requires explicit ownership, routing, policy distribution, and handoff protocols.
- Global views may be eventually consistent.
- Cross-region workflows are more complex than single-database transactions.
- An unreachable cell cannot be assumed stopped or harmless.

## Required Invariants

- One authoritative owner per active mission at a time.
- Stale owners cannot issue accepted commands after a valid fencing transition.
- Reservations and regional capacity are revalidated by the authoritative owner.
- No handoff resumes physical execution before pending command outcomes are reconciled.
- A regional cell must not infer flight permission from unavailable global services or stale data.

## Validation Criteria

- Split-brain, partition, failover, and handoff tests are completed.
- Regional ownership is observable and auditable.
- Recovery verifies fencing before resuming commands.
- Global and regional data responsibilities are documented.

## Review Triggers

Reassess if jurisdictional requirements, cross-region mission patterns, or consistency and recovery needs change.

## Related Decisions

- ADR-003: PostgreSQL for Control-Plane State
- ADR-012: Single-Region-First Rollout
