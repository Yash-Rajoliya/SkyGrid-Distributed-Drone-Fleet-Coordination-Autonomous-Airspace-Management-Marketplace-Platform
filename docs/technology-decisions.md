
# Technology Decisions

## 1. Purpose

This document summarizes the proposed technology baseline and the reasoning behind it. Detailed decisions belong in Architecture Decision Records under `docs/adrs/`.

Technology selection is provisional until validated against requirements, operational capability, security constraints, and representative workloads.

## 2. Technology baseline

| Concern | Proposed choice | Primary reason | Important trade-off |
|---|---|---|---|
| Cloud | AWS | Broad managed infrastructure and regional deployment capabilities | Cloud-provider coupling and service-specific limits |
| Container orchestration | Kubernetes / Amazon EKS | Deployment automation, workload isolation, and scaling | Operational complexity and control-plane dependencies |
| Core services | Go | Strong concurrency support, compiled binaries, and practical service operations | Requires disciplined API and package design |
| AI and optimization | Python | Mature numerical, ML, and optimization ecosystem | Runtime and dependency management require care |
| Web interfaces | React + TypeScript | Component ecosystem and static type checking | Frontend complexity can grow without clear module boundaries |
| Transactional data | PostgreSQL | Relational integrity and transactional semantics | Hot partitions and high write rates require workload-aware design |
| Geospatial data | PostGIS | Spatial indexing and geospatial query capabilities | Spatial query performance depends on data modeling and query shape |
| Event streaming | Kafka | Durable partitioned event streams and consumer groups | Ordering is partition-scoped; operating and tuning Kafka adds complexity |
| Ephemeral state/cache | Redis | Low-latency access to short-lived and derived state | Eviction, failover, and stale-cache behavior must be designed |
| Historical objects | Amazon S3 | Durable object storage for large historical datasets and artifacts | Object storage is not a transactional command store |
| Search/analytics | OpenSearch | Search and exploratory analysis over indexed data | Indexed data is derived and may lag the system of record |
| Infrastructure as code | Terraform | Reviewable and repeatable infrastructure changes | State management and module governance are required |
| Observability | OpenTelemetry, Prometheus, Grafana, Loki, Tempo | Standardized instrumentation and metrics/logs/traces | Cardinality, storage cost, and retention require controls |

## 3. Data-store responsibilities

### PostgreSQL and PostGIS

Use PostgreSQL for authoritative transactional records where relational constraints, transactions, and auditable updates are required. Use PostGIS for relevant spatial entities and queries.

Do not use a single global database as an implicit cross-region transaction coordinator. Regional ownership and replication boundaries must be explicit.

### Kafka

Use Kafka for asynchronous event distribution, telemetry streams, and integration between independently scaling components. Kafka is not the source of truth for every business entity unless a specific event-sourced design is explicitly adopted.

### Redis

Use Redis for caches, short-lived coordination state, rate-limit counters, and other explicitly ephemeral workloads. If Redis state is lost, the system must have a defined reconstruction or safe-degradation strategy.

### S3

Use S3 for historical telemetry, replay datasets, exports, and large immutable artifacts. Sensitive datasets require access controls, encryption, retention policies, and deletion rules.

### OpenSearch

Use OpenSearch for searchable and analytical projections. Updates may be asynchronous, so applications must not assume indexed results are transactionally current.

## 4. Service-language boundaries

Go is the default for core operational services, command handling, gateways, and high-concurrency APIs. Python is the default for model inference, optimization, simulation tooling, and data-science workflows.

Language selection does not determine safety authority. Regardless of implementation language, safety checks must have explicit contracts, bounded execution, tested behavior, and fail-closed handling where required.

## 5. Deployment model

The initial deployment should use a limited number of environments and a single-region-first rollout. Regional cells may be deployed as the architecture matures, but each cell must have defined ownership, failure isolation, observability, and recovery behavior.

Avoid introducing service mesh, multiple databases for the same ownership domain, or additional orchestration frameworks without an identified requirement and measurable benefit.

## 6. Selection criteria

A technology proposal must address:

- Functional fit and operational constraints.
- Latency, throughput, and data volume.
- Failure behavior and recovery.
- Security, identity, encryption, and patching.
- Cost at expected and peak load.
- Team capability and support burden.
- Portability and lock-in.
- Testing, observability, and upgrade strategy.
- Migration and exit costs.

## 7. Change process

A material change requires an ADR that records context, decision, alternatives, consequences, risks, and status. Related documentation and implementation inventories must be updated in the same change set.

No technology choice should be described as universally optimal. It is selected for a defined workload and set of constraints.
