
# ADR-003: PostgreSQL for Control-Plane System of Record

- **Status:** Accepted
- **Decision type:** Persistence and transaction boundaries

## Context

Mission lifecycle, fleet membership, reservations, authorization metadata, ownership leases, configuration versions, and operational records require durable transactional state and explicit integrity constraints.

Some entities also require relational queries and spatial operations.

## Decision

Use PostgreSQL as the authoritative transactional system of record for control-plane entities. Use PostGIS where spatial types, indexes, and spatial predicates are needed.

Define ownership and transaction boundaries explicitly. Use database constraints, transactions, optimistic concurrency or equivalent version checks, and unique idempotency keys where appropriate.

A regional cell owns the authoritative records for its regional operational scope. Global services may maintain global metadata and routing information, but global metadata must not silently replace regional mission authority.

Redis and OpenSearch may serve derived views; neither becomes the authoritative source for mission ownership or command authorization.

## Alternatives Considered

1. **Document database as the primary store:** Flexible data structures, but the platform still needs relational integrity, transactional workflows, and spatial capabilities.
2. **Distributed SQL globally from the beginning:** May provide additional topology options but introduces complexity that must be justified by actual consistency, latency, and availability requirements.
3. **Separate database for every entity type:** Can isolate workloads but increases cross-service coordination and data-consistency complexity.

## Consequences

### Positive

- Mature transactional and relational capabilities.
- Constraints can protect against duplicate reservations and invalid state transitions.
- PostGIS supports spatial queries alongside domain data.
- SQL supports operational investigation and controlled migrations.

### Negative and Risks

- Large write volumes and spatial queries require careful indexing and partitioning.
- Regional failover and recovery must address ownership and in-flight transactions.
- Cross-region synchronous transactions are not assumed.
- A database commit does not prove a physical drone operation completed.

## Consistency Rules

- Durable mission state and ownership transitions must be committed before downstream effects rely on them.
- Use an outbox or equivalent reliable publication mechanism for important domain events.
- Use fencing epochs to prevent a stale mission owner from issuing accepted commands.
- Treat caches and analytical indexes as projections that can be rebuilt from authoritative records and retained events where possible.

## Validation Criteria

- Transaction boundaries and data ownership are documented.
- Migrations are backward-compatible where required by rollout sequencing.
- Backup restoration and integrity verification are tested.
- Reservation concurrency, ownership changes, and stale-version rejection are tested under contention.

## Review Triggers

Reassess if transactional throughput, global consistency needs, data volume, or recovery objectives outgrow the selected topology.

## Related Decisions

- ADR-004: Redis for Cache and Ephemeral State
- ADR-006: OpenSearch for Analytics
- ADR-009: PostGIS for Spatial Data
