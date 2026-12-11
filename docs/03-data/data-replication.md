# Data Replication

## 1. Purpose

Replication improves availability, read capacity, and recovery, but can introduce lag, conflicts, and data residency risks. Each replicated dataset must define its consistency and failover semantics.

## 2. Replication Categories

- PostgreSQL synchronous or asynchronous replicas.
- Redis replicas for availability and selected read scaling.
- Kafka replication within a cluster and, where required, cross-region replication.
- S3 object replication for selected datasets.
- OpenSearch replicas and rebuildable cross-region projections.

Replication factor and topology are deployment decisions to be validated against availability, latency, and cost requirements.

## 3. Source of Truth

Replication does not change the authoritative owner. A read replica is not an independent writer. A replicated projection remains a projection. A cross-region copy of mission data must not become writable authority without a controlled ownership transfer.

## 4. Replication Lag

Monitor replication lag and expose freshness to callers. If a replica is too stale for the requested operation, route to the authoritative owner or reject/defer the operation. Safety-sensitive workflows must not assume replication is synchronous unless that guarantee is explicitly configured and verified.

## 5. Failover and Fencing

Before promoting a new writer, prevent the old writer from accepting valid writes. Use platform-specific fencing, ownership epochs, and routing changes. Validate the new owner's state and reconcile in-flight transactions and commands.

## 6. Conflict Handling

Avoid multi-writer replication for mission lifecycle and command-sequence state unless a formally verified conflict-resolution model exists. For replicated telemetry, preserve source identity and sequence; duplicates can be deduplicated, while conflicting observations should be retained as quality issues rather than silently overwritten.

## 7. Data Residency

Replication targets must be approved for the source dataset's classification, customer agreement, and jurisdiction. Cross-region replication must not be enabled globally by default for sensitive datasets.

## 8. Recovery Testing

Test loss of a replica, delayed replication, failover during writes, region isolation, and recovery from corrupted projections. Measure actual data loss and recovery duration rather than assuming the configured topology guarantees the intended RPO/RTO.

## 9. Related Documents

- `data-locality.md`
- `backup-and-restore.md`
- `../04-distributed-systems/split-brain-prevention.md`
- `../04-distributed-systems/disaster-recovery.md`