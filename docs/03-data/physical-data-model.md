# Physical Data Model

## 1. Purpose

This document outlines how the logical model maps to physical stores. Exact table definitions, indexes, partition sizes, and resource settings must be validated against measured workload and selected database versions.

## 2. PostgreSQL/PostGIS Layout

Use service-owned schemas or databases according to the operational isolation model. Candidate table families include:

- `identity.organizations`, `identity.users`, `identity.role_bindings`
- `fleet.drones`, `fleet.fleets`, `fleet.fleet_memberships`, `fleet.drone_capabilities`
- `airspace.volumes`, `airspace.restrictions`, `airspace.reservations`
- `marketplace.listings`, `marketplace.reservations`, `marketplace.pricing_quotes`
- `mission.missions`, `mission.route_plans`, `mission.mission_assignments`, `mission.transitions`
- `command.commands`, `command.command_receipts`, `command.command_outcomes`
- `safety.decisions`, `safety.emergency_actions`, `audit.audit_records`
- `archive.archive_manifests`, `archive.object_metadata`

These are logical examples, not a requirement to place all schemas in one shared database. Ownership and access control must remain enforceable if schemas share a cluster.

## 3. Keys and Types

- Use UUIDs or another globally collision-resistant identifier for distributed entities.
- Use `timestamptz` for instants.
- Use `jsonb` only for flexible, versioned payloads that do not need extensive relational constraints.
- Use appropriate PostGIS geometry/geography types with explicit SRIDs.
- Use integer or bigint types for bounded counters and monotonic sequences, with overflow policy.
- Use numeric decimal types for monetary values, not binary floating-point.
- Store hashes and signatures using well-defined binary or encoded formats.
- Store event schema version and command sequence explicitly.

## 4. Indexing Strategy

Candidate indexes:

- B-tree indexes for tenant, entity ID, status, and time-based lookup.
- Composite indexes aligned to the actual query prefix, such as `(owner_region, status, updated_at)`.
- GiST indexes for spatial geometry queries.
- Time-oriented indexes for recent mission transitions and operational audit retrieval.
- Unique indexes for idempotency keys and scoped command sequences.
- Partial indexes for active reservations or nonterminal missions only where query patterns justify them.

Avoid adding every possible index. Indexes increase write amplification and storage costs; validate plans with representative data.

## 5. Partitioning Candidates

Partition high-volume append-oriented tables by time, region, or a composite strategy where the chosen database supports the required constraints. Examples include telemetry landing metadata, audit records, and mission transition history.

Partition keys must align with query patterns and retention deletion. Unique constraints across partitions require special care because database support can depend on the partition key.

## 6. Redis Physical Structures

Use namespaced keys such as:

- `drone-state:{region}:{drone_id}`
- `mission-lease:{region}:{mission_id}`
- `rate-limit:{tenant_id}:{bucket}`
- `idempotency:{service}:{scope}:{key}`

Redis Cluster hash tags should be used only when related keys need deliberate co-location. Key expiry is mandatory for ephemeral records. Redis loss must not erase the only authoritative mission state or safety audit.

## 7. Object Storage Layout

A candidate S3 key convention is:

` s3://<bucket>/<environment>/<region>/<dataset>/date=YYYY-MM-DD/hour=HH/<object-id>.parquet `

Do not place raw personal identifiers in object paths. Use bucket policies, encryption, checksums, versioning, lifecycle rules, and controlled cross-region replication where required. Exact bucket names and retention values are environment-specific.

## 8. OpenSearch Layout

Use versioned index families such as `telemetry-events-v1-*`, `mission-operations-v1-*`, and `safety-audit-search-v1-*`, subject to data classification and retention. Apply mappings that avoid uncontrolled dynamic field explosion. OpenSearch documents must contain source references and ingestion timestamps to support freshness checks.

## 9. Migration Strategy

1. Create versioned migrations with explicit ownership.
2. Apply changes through controlled deployment automation.
3. Use expand-and-contract changes for rolling deployments.
4. Backfill in bounded batches with progress checkpoints.
5. Verify row counts, checksums, and application invariants.
6. Switch reads or writes only after validation.
7. Keep rollback procedures compatible with the deployed application version.

## 10. Operational Validation

Test database failover, restore duration, query plans, index growth, partition rollover, Redis eviction, S3 write failures, OpenSearch reindexing, and Kafka-to-storage lag. Physical tuning values are implementation decisions and must not be presented as measured facts before testing.

## 11. Related Documents

- `database-selection.md`
- `postgresql-postgis.md`
- `redis-hot-state.md`
- `s3-data-lake.md`
- `opensearch-analytics.md`
- `data-partitioning.md`
- `data-sharding.md`