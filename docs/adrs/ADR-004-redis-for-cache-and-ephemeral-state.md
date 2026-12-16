
# ADR-004: Redis for Cache and Ephemeral State

- **Status:** Accepted
- **Decision type:** Caching and transient state

## Context

The platform needs low-latency access to selected hot data, including cached read models, rate-limit counters, short-lived coordination data, and rebuildable operational projections.

The system also contains safety-critical ownership and mission state that must not be made dependent on a cache with weaker durability or failover semantics.

## Decision

Use Redis for cache and ephemeral state only where its data lifecycle and failure behavior are explicitly defined.

Appropriate uses may include:

- Cache entries derived from authoritative records.
- Short-lived rate-limit and admission-control state.
- Performance-oriented read models.
- Temporary coordination state with a documented recovery mechanism.

Durable mission records, authoritative reservation state, command ledgers, audit evidence, and ownership transitions remain in their designated durable systems.

If Redis supports a coordination optimization, correctness must still be enforced through authoritative transactions, fencing tokens, version checks, or another explicitly designed mechanism.

## Alternatives Considered

1. **PostgreSQL for every hot read:** Reduces infrastructure variety but may increase latency and load for highly repetitive reads.
2. **In-process caches only:** Reduce network hops but complicate invalidation, consistency, and cross-instance behavior.
3. **Redis as the mission source of truth:** Rejected because ephemeral-state semantics are inappropriate as the sole authority for critical durable mission ownership and recovery.

## Consequences

### Positive

- Low-latency reads for suitable hot paths.
- Reduces repeated access to authoritative databases.
- Supports common rate-limiting and ephemeral coordination patterns.

### Negative and Risks

- Cache invalidation and stale values must be handled explicitly.
- Redis outages may reduce performance or disable dependent optimizations.
- Persistence and failover configuration do not automatically make every key authoritative.
- Incorrect use of cache locks can introduce split-brain or stale-owner hazards.

## Failure Behavior

On cache loss or stale data, dependent services must fall back to authoritative sources, fail closed for critical checks where required, or degrade safely. A cache miss or outage must never be interpreted as proof that a resource is available or a mission is unowned.

## Validation Criteria

- Each key class has a TTL, invalidation policy, and rebuild strategy.
- Cache outage and stale-read behavior are tested.
- Safety-critical workflows remain correct without trusting Redis as the sole authority.
- Metrics expose hit rate, latency, memory pressure, evictions, and connection failures.

## Review Triggers

Reassess if proposed uses introduce durable ownership, financial, audit, or safety-critical state into Redis.

## Related Decisions

- ADR-003: PostgreSQL for Control-Plane State
- ADR-008: Regional-Cell Architecture
