
# ADR-005: S3 for Historical Data

- **Status:** Accepted
- **Decision type:** Object storage and data lifecycle

## Context

The platform produces historical telemetry, event archives, simulation outputs, approved replay datasets, reports, and selected recovery artifacts. These workloads differ from low-latency transactional access.

## Decision

Use Amazon S3 for historical and object-oriented data, subject to retention, security, integrity, and residency requirements.

Organize data by documented dataset, region, time range, schema version, and provenance. Use versioning, encryption, access policies, lifecycle rules, and integrity checks where appropriate to the dataset's risk and retention requirements.

Maintain clear separation between raw source records, normalized telemetry, derived analytics, and approved replay inputs.

S3 is not the live mission control-plane database. Restoring historical data does not, by itself, establish current mission state or authorize a command.

## Alternatives Considered

1. **Keep all history in PostgreSQL:** Simplifies some queries but can increase transactional storage and operational cost.
2. **Use OpenSearch as the archive:** Optimized for search, not as the sole long-term archive for all historical datasets.
3. **Store history only in Kafka:** Kafka retention serves streaming use cases; it does not replace an explicitly governed historical data lifecycle.

## Consequences

### Positive

- Suitable separation of historical storage from transactional workloads.
- Supports lifecycle policies and data organization by dataset.
- Provides a basis for approved analytics and offline replay workflows.

### Negative and Risks

- Retrieval latency and request costs differ from databases.
- Object schemas and manifests require governance.
- Cross-region copies may have security, cost, and residency implications.
- Archived data may be incomplete or delayed; consumers must respect freshness and provenance.

## Integrity and Recovery

Historical records used for investigations or replay must have integrity metadata and source provenance. Replay must be explicitly authorized and isolated from live command issuance. A replayed event is evidence for analysis, not permission to repeat a physical action.

## Validation Criteria

- Retention and deletion policies are defined for each dataset class.
- Access is least-privilege and audited.
- Integrity verification and restore tests are performed.
- Replay tools enforce isolation and prevent accidental live side effects.

## Review Triggers

Reassess when retention, residency, historical-query, recovery, or cost requirements change.

## Related Decisions

- ADR-002: Kafka for Event Streaming
- ADR-006: OpenSearch for Analytics
- ADR-012: Single-Region-First Rollout
