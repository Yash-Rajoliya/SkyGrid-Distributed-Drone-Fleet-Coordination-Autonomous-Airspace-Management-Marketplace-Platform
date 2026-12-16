
# ADR-006: OpenSearch for Analytics

- **Status:** Accepted
- **Decision type:** Search and analytical projections

## Context

Operators and authorized users need to search and aggregate selected operational data, inspect trends, investigate incidents, and visualize telemetry-derived information. These queries should not overload the transactional system of record.

## Decision

Use OpenSearch for suitable search, analytical, and dashboard-oriented projections.

Populate indexes from authorized event consumers or controlled ingestion pipelines. Define mappings, index templates, lifecycle policies, access controls, and projection rebuild procedures. Track indexing lag and document freshness.

OpenSearch is not authoritative for mission ownership, resource reservations, command authorization, or final safety decisions. Before a safety-sensitive action, services must retrieve and validate current authoritative state through the appropriate control path.

## Alternatives Considered

1. **Query PostgreSQL for all analytics:** Keeps fewer systems but risks coupling analytical scans and search workloads to transactional operations.
2. **Use a data warehouse for all queries:** May suit large offline analytical workloads but is not necessarily the best fit for interactive operational search.
3. **Build custom search infrastructure:** Offers control at the cost of additional development and operations.

## Consequences

### Positive

- Supports interactive search and analytics over derived data.
- Isolates many read-heavy queries from transactional workloads.
- Enables operational dashboards and incident investigation.

### Negative and Risks

- Indexing is asynchronous; projections can lag.
- Reindexing and mapping evolution require planned procedures.
- Aggregations and high-cardinality fields can be expensive.
- An apparently current index can still be stale relative to authoritative state.

## Data Handling

- Exclude or redact sensitive fields that are not required for search.
- Apply tenant and authorization boundaries to queries and indexes.
- Use explicit freshness indicators for operational dashboards.
- Rebuild projections from approved durable sources rather than treating the index as the only copy.

## Validation Criteria

- Index lag and indexing failures are observable.
- Mapping changes and projection rebuilds are tested.
- Access control and tenant isolation are verified.
- Safety-critical workflows do not trust search results as authorization evidence.

## Review Triggers

Reassess if analytical workload, data sensitivity, query patterns, or retention requirements materially change.

## Related Decisions

- ADR-003: PostgreSQL for Control-Plane State
- ADR-005: S3 for Historical Data
