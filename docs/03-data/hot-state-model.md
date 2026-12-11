# Hot-State Model

## 1. Purpose

The hot-state model defines the low-latency operational view of drones, missions, and regional coordination. Hot state is optimized for reads and fast updates; it does not replace authoritative records or validated physical observations.

## 2. State Categories

| State | Preferred authority | Hot projection |
|---|---|---|
| Drone registration and capabilities | Fleet service database | Optional cached summary |
| Latest known telemetry | Validated telemetry stream and durable source records | Redis projection |
| Mission lifecycle | Mission orchestrator database | Cached read model |
| Current mission owner | Authoritative lease/epoch mechanism | Lease cache or coordination record |
| Command sequence | Authoritative command boundary | Cached sequence hint only |
| Safety decision | Safety authority and durable record | Short-lived decision reference where needed |
| Dashboard aggregate | Derived analytics pipeline | Redis or analytics cache |

## 3. Drone State Projection

A projection should carry:
- Drone ID and owner region.
- Last accepted source sequence.
- Last event time and ingestion time.
- Position and motion summary.
- Battery/health summary where supported.
- Quality and freshness status.
- Source event ID.
- Projection version.

A stale projection must be labelled stale. It must not be presented as a verified current physical state.

## 4. Freshness Policy

Freshness thresholds vary by telemetry type, aircraft capability, operational risk, and control mode. Define policy-specific thresholds rather than one universal timeout.

When telemetry is stale:
1. Mark state as stale or unknown.
2. Prevent planning paths that require fresh state.
3. Apply configured safe-degradation behavior.
4. Escalate to the appropriate operator or safety workflow.
5. Reconcile when fresh telemetry returns.

## 5. Update Strategy

Use idempotent, version-aware updates. Reject older sequences when the source sequence is trustworthy. If sequence metadata is absent or resets, use a documented session/epoch strategy rather than assuming timestamps provide total ordering.

## 6. Cache Miss and Redis Failure

A cache miss triggers an authoritative read, rebuild, or safe degraded response. During Redis failure, the system must not infer that the drone is idle, available, or safe. Continue only workflows whose correctness can be maintained without the missing projection.

## 7. Expiry and Eviction

Define TTLs by state class and ensure expiry does not delete the authoritative source. Monitor eviction rates, projection age, key cardinality, update errors, and stale-state frequency.

## 8. Related Documents

- `redis-hot-state.md`
- `data-consistency-boundaries.md`
- `../04-distributed-systems/state-reconciliation.md`
- `../04-distributed-systems/load-shedding.md`