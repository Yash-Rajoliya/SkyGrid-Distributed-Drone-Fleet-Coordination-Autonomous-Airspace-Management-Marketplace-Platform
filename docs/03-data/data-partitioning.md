# Data Partitioning

## 1. Purpose

Partitioning divides a dataset into manageable segments within a storage system. It is distinct from sharding, which distributes ownership or storage across independent database nodes or clusters.

## 2. Partitioning Dimensions

Potential dimensions include:
- Event time or ingestion date.
- Region.
- Tenant, where cardinality and workload justify it.
- Entity key, such as drone ID.
- Data lifecycle class.

The partition key must reflect access patterns, retention, and the storage engine's capabilities.

## 3. PostgreSQL

Consider time partitioning for large append-oriented tables such as mission transition history, audit history, and ingestion metadata. Ensure query predicates include partition keys where possible. Verify unique constraints and foreign-key behavior under the chosen partition design.

Partitioning small tables without a demonstrated benefit increases complexity and should be avoided.

## 4. Kafka

Choose keys that preserve the required ordering scope. A drone ID key can preserve per-drone partition ordering, while a mission ID key can preserve per-mission event ordering. These requirements may need separate topics or derived streams; a single key cannot guarantee ordering across unrelated entities.

Partition count is an operational scaling parameter and should be benchmarked with expected consumer parallelism and rebalancing behavior.

## 5. S3

Use coarse date/region/dataset partitions that support common scans without generating excessive small objects. Prefer manifest-driven compaction and bounded file sizes.

## 6. OpenSearch

Use time-based index patterns or data streams where appropriate. Control shard count and index rollover based on measured document volume and query behavior, not arbitrary fixed counts.

## 7. Skew and Hot Partitions

Monitor traffic and storage by partition. A small number of unusually active drones, tenants, or regions can create skew. Avoid adding random suffixes to keys when doing so would destroy required ordering or complicate aggregation.

## 8. Retention

Partitioning may simplify bulk deletion or archival, but dropping a partition is safe only after policy, legal hold, downstream dependencies, and backup implications are checked.

## 9. Validation

Test realistic key distributions, late events, hot entities, partition movement, consumer rebalances, and retention jobs.

## 10. Related Documents

- `data-sharding.md`
- `telemetry-data-model.md`
- `data-retention.md`
- `../04-distributed-systems/backpressure.md`