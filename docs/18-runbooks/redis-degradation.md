
# Runbook: Redis Degradation

## Symptoms

- Elevated Redis latency or connection errors
- Cache misses, evictions, or memory pressure
- Stale fleet-state projections
- Failed rate-limit or ephemeral coordination operations

## Triage

1. Identify affected Redis deployment, keys/data class, region, and dependent services.
2. Inspect memory, eviction, latency, connections, replication, and failover events.
3. Determine whether the affected data is cache-only, rebuildable projection, or explicitly critical ephemeral coordination state.
4. Check authoritative database health and telemetry freshness.

## Containment

- Reduce nonessential cache load and expensive queries.
- Avoid unbounded retries and connection storms.
- Apply approved fallback behavior for each dependent operation.
- If a key supports ownership, locking, or command coordination, do not assume cache recovery proves ownership correctness.

## Recovery

1. Restore Redis health or execute the approved replacement procedure.
2. Rebuild disposable projections from authoritative sources.
3. Refresh projections using version-aware, idempotent updates.
4. Validate TTLs and freshness.
5. Revalidate any coordination function that relied on Redis.
6. Resume dependent traffic gradually.

## Safety Restrictions

Redis must not be treated as authoritative proof of mission ownership unless a specific approved design explicitly establishes that role. If ownership or command authorization becomes ambiguous, restrict the affected operation.

## Closure

Confirm latency and memory stability, projection freshness, dependency behavior, and absence of stale coordination state.
