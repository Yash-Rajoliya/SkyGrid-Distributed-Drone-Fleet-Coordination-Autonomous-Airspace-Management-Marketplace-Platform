# Partitioning and Ordering

## 1. Purpose

Partitioning determines event distribution and consumer parallelism. Ordering rules determine which sequence guarantees consumers may rely on.

The platform does not provide a universal total order across all events. Ordering must be defined at the narrowest scope that satisfies each domain invariant.

## 2. Partition key selection

Choose a key that aligns with the entity whose transitions require ordering.

| Event family | Candidate key | Reason |
|---|---|---|
| Mission lifecycle | `mission_id` | Preserve order of mission events |
| Drone state | `drone_id` | Preserve order of observations or state updates for a drone |
| Fleet membership | `fleet_id` | Serialize changes to a fleet's membership projection when required |
| Reservation lifecycle | `reservation_id` | Order events for one reservation |
| Payment lifecycle | `payment_id` | Order provider-related payment facts |
| Airspace restriction | `restriction_id` | Order versions for a single restriction |

A spatial workload may require a different key strategy to distribute hot areas. If one key is used for both ordering and geographic load distribution, assess hotspot risk and correctness trade-offs.

## 3. Guarantees and limits

Kafka preserves order within a partition as records are appended and read. It does not guarantee order across partitions, topics, consumer groups, or independently replicated regions.

Producer retries and configuration must be set to preserve the ordering expected by the selected client and broker configuration. The deployed configuration must be tested, not assumed.

## 4. Aggregate versions

Where the domain supports aggregate versioning, include the version in the event and validate it against the consumer's current projection.

- Duplicate version: likely duplicate delivery; deduplicate or verify identical content.
- Older version: stale event; ignore only if the consumer's contract permits it.
- Expected next version: apply if invariants pass.
- Version gap: defer, retry, rebuild, or reconcile according to the domain policy.

A consumer must not skip a gap in mission or safety-relevant state merely to improve throughput.

## 5. Command sequencing

Command sequence numbers and ownership fencing tokens belong to the command/control contract, not merely to Kafka offsets. A command receiver must validate sequence, expiry, authorization, and ownership independently.

Kafka offsets do not prove that a physical command was executed. Event order must not be treated as a substitute for trusted command receipts or telemetry.

## 6. Hot partitions

Monitor per-partition traffic and consumer lag. A single very active drone, fleet, or geographic key can become a hotspot. Mitigations may include splitting non-order-sensitive event families, separating telemetry from lifecycle streams, or changing aggregation design.

Do not split a stream's key solely to increase throughput if doing so breaks a required per-aggregate invariant.

## 7. Partition expansion

Partition expansion may remap keys and affect ordering across the transition. Before expansion:

1. Identify aggregate ordering requirements.
2. Verify producer and consumer behavior.
3. Plan a controlled migration if strict continuity is required.
4. Observe key skew and lag after the change.
5. Document rollback constraints.

## 8. Cross-region events

Cross-region replication introduces delay and possible reordering relative to local events. Preserve source-region identity, source event ID, source aggregate version, and replication metadata. Consumers must apply the owning domain's conflict-resolution rules.

## 9. Testing

Test duplicate, stale, out-of-order, missing, and delayed events. Verify consumer behavior during rebalance, restart, partition expansion, regional disconnection, and replay.