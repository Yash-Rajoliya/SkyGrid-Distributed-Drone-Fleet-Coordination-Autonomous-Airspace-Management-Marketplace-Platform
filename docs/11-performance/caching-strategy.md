# Caching Strategy

## 1. Purpose

Reduce repeated computation and data access without allowing stale cache state to become authoritative for safety, authorization or exclusive-resource allocation.

## 2. Cacheable Data

Potential cache candidates include reference metadata, static capability descriptions, versioned airspace discovery indexes, nonauthoritative route-search artifacts, user interface read models and frequently accessed configuration.

The cacheability of each item must be documented with its owner, source of truth, key dimensions, TTL, invalidation method and acceptable staleness.

## 3. Redis Responsibilities

Redis stores ephemeral or rebuildable hot state. It is not the authoritative record for mission ownership, final reservation commitment or irreversible payment/settlement outcomes.

A Redis eviction, restart or failover must not corrupt authoritative mission state.

## 4. Cache Keys

Keys must include all dimensions that materially affect results, such as tenant, region, policy version, geometry version, vehicle capability class or time window. Avoid ambiguous keys that allow one tenant or policy scope to reuse another's data.

## 5. Invalidation

Use explicit versioning, bounded TTLs and event-driven invalidation where appropriate. Event-driven invalidation alone may fail during delivery gaps, so include expiry or version validation for correctness-sensitive discovery data.

## 6. Stampedes and Hot Keys

Use request coalescing, jittered expiry, bounded refresh concurrency and controlled fallbacks. Avoid unbounded lock waiting or refresh fan-out. Hot-key mitigation must preserve per-key consistency requirements.

## 7. Cache Failure

Define behavior for cache unavailability and eviction. Noncritical reads may fall back to the authoritative store within a bounded budget. If a required safety or authorization input cannot be established, do not treat cache absence as approval.

## 8. Metrics

Monitor hit/miss ratio, latency, memory, evictions, key cardinality, refresh failures, stale-result rejection and fallback load. A high hit ratio is not success if the cached data is incorrect or excessively stale.

## 9. Testing

Test cold start, cache loss, stale versions, concurrent refresh, key skew, TTL expiry and dependency degradation. Verify that rebuilding the cache from authoritative data is safe and repeatable.