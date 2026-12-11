# Data Sharding

## 1. Purpose

Sharding distributes data ownership across independent database instances or clusters. It supports horizontal scale and regional isolation, but introduces routing, migration, rebalancing, and recovery complexity.

## 2. Sharding Strategy

Use region as the primary operational boundary, then assign regional data across cells or shards based on a stable partition function. Within a region, candidate shard keys include tenant ID, drone ID, or mission ID depending on the aggregate and its transaction requirements.

Avoid choosing a key solely because it distributes writes evenly. The key must also preserve the invariants and access paths required by the domain.

## 3. Ownership and Routing

A routing directory maps an entity or shard key to its current region/cell owner and ownership epoch. The directory is a routing aid, not a second authoritative writer. Services validate that the request reached the current owner before committing sensitive changes.

## 4. Cross-Shard Operations

Avoid synchronous cross-shard transactions in critical operational paths. Use explicit sagas or workflows for cross-domain operations, with idempotent steps and compensating actions.

A mission's authoritative lifecycle should have one active owner at a time. Related command sequencing and mission transition records must remain scoped to that ownership.

## 5. Rebalancing

A controlled shard migration should:
1. Select a target shard and verify capacity.
2. Establish a migration epoch.
3. Copy a consistent snapshot.
4. Replicate or capture subsequent changes.
5. Validate row counts, checksums, and invariants.
6. Fence the old writer.
7. Switch routing and ownership metadata.
8. Verify the new owner.
9. Retain a rollback path until stability criteria pass.

Do not allow both source and destination to accept authoritative writes simultaneously.

## 6. Hot Shards

Monitor request rate, write latency, storage, lock contention, and per-shard lag. Use measured evidence before resharding. A single highly active tenant or mission may require a different aggregate design rather than simply adding shards.

## 7. Regional Isolation

Regional shards should continue eligible local operations during a global control-plane outage if local policy, authorization material, and safety inputs remain valid. If essential safety inputs expire, the cell must degrade safely rather than bypassing policy.

## 8. Related Documents

- `data-partitioning.md`
- `data-locality.md`
- `../04-distributed-systems/shard-ownership.md`
- `../04-distributed-systems/split-brain-prevention.md`