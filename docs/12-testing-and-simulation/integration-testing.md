# Integration Testing

## 1. Purpose

Verify that services and infrastructure components work correctly together, including failure and recovery behavior.

## 2. Integration Boundaries

Test:

- Go services with PostgreSQL/PostGIS.
- Event producers and consumers with Kafka.
- Hot-state projections with Redis.
- Historical writes and reads with S3-compatible test infrastructure.
- Analytical indexing with OpenSearch.
- API gateway authentication and service authorization.
- Planning workers with mission orchestration.
- Observability propagation across HTTP, RPC and Kafka.

## 3. Environment Strategy

Use isolated ephemeral environments or dedicated test namespaces with explicit resource limits. Pin container and dependency versions where reproducibility matters.

Tests must not share mutable state with production or unrelated suites.

## 4. Data and Transactions

Test transaction rollback, uniqueness constraints, concurrent reservation attempts, lock contention, migrations and database restart behavior.

Validate that a committed authoritative state transition and its associated event publication use the documented consistency pattern, such as a transactional outbox where appropriate.

## 5. Kafka Behavior

Test duplicate delivery, consumer restart, rebalance, partition assignment, offset handling, poison messages and schema evolution. Assert idempotent outcomes rather than assuming exactly-once effects across independent systems.

## 6. Redis Behavior

Test cache misses, stale versions, eviction, restart and temporary unavailability. Verify that authoritative decisions remain correct without Redis.

## 7. Dependency Failure

Introduce timeouts and failures at controlled integration boundaries. Verify bounded retries, circuit breakers, deadlines, error classification and recovery.

## 8. Cleanup

Use unique test namespaces, deterministic fixtures and cleanup routines. Preserve diagnostic artifacts when a test fails.

## 9. Acceptance

Integration tests must demonstrate expected behavior under both normal and selected degraded conditions, not merely prove that service health endpoints return success.