
# Assumptions

## 1. Purpose

This document records assumptions used to frame the initial architecture. Assumptions are not guaranteed facts. Each must be validated, assigned an owner where material, and revisited when evidence contradicts it.

## 2. Platform Assumptions

| ID | Assumption | Validation approach |
|---|---|---|
| ASM-001 | The platform will initially target a cloud-native deployment model. | Confirm deployment and operational requirements |
| ASM-002 | AWS is the primary cloud for the initial reference architecture. | Validate organizational, regional, and service availability constraints |
| ASM-003 | Kubernetes is the intended container orchestration platform. | Validate workload, operational, and cost requirements |
| ASM-004 | Core backend services will primarily use Go. | Validate team capability, libraries, and measured performance |
| ASM-005 | Python will host AI, optimization, and selected analytical workloads. | Validate model-serving and runtime requirements |
| ASM-006 | React and TypeScript will be used for the principal web interface. | Validate user workflows and frontend requirements |
| ASM-007 | PostgreSQL/PostGIS will be the principal transactional and spatial data foundation. | Validate transaction patterns and spatial query performance |
| ASM-008 | Kafka will provide durable asynchronous event transport. | Validate ordering, throughput, retention, and recovery requirements |
| ASM-009 | Redis will store caches and explicitly ephemeral state, not silently replace authoritative records. | Review each proposed Redis data structure and recovery path |
| ASM-010 | S3 will store historical objects and selected replay artifacts. | Validate retention, access, and retrieval requirements |
| ASM-011 | OpenSearch will serve derived search and analytical projections. | Validate indexing delay, query needs, and rebuild strategy |
| ASM-012 | OpenTelemetry-compatible instrumentation will be used where practical. | Validate instrumentation coverage and operational integration |

## 3. Domain Assumptions

- The platform must represent multiple drone capabilities and operating constraints.
- Pilot eligibility and operational authorization are distinct checks.
- Airspace constraints can vary by geography, altitude, time, jurisdiction, and operational context.
- Mission execution may span multiple services and external connectivity systems.
- Telemetry may be delayed, duplicated, missing, malformed, or out of order.
- Payment and external-provider operations can produce ambiguous outcomes.
- AI and optimization results may be uncertain or invalid and require independent validation.

## 4. Operating Assumptions

- Human-controlled, semi-autonomous, and fully autonomous workflows are separate supported operating modes.
- Fully autonomous operation means continuous human input is not required for every decision; it does not mean unrestricted system authority.
- Human takeover and emergency control require explicit priority and transition rules.
- The platform cannot assume that connectivity is continuously available.
- Recovery must distinguish confirmed outcomes from unknown outcomes.
- External weather, airspace, and identity data require source and freshness assessment.

## 5. Scale Assumptions

The architecture is being evaluated against ambitious future capacity hypotheses. These are not commitments until validated:

- 10 million or more registered drones.
- 5 million active drones per day.
- Up to 1 million concurrent missions.
- More than 10 million telemetry or event records per second.
- Up to 250,000 API requests per second.
- Up to 25,000 planning requests per second.

The figures may refer to different workload categories and must not be summed as if they were the same unit. Each needs an explicit workload profile, measurement boundary, and acceptance test.

## 6. Governance Assumptions

- Regulatory requirements will vary by operating jurisdiction and use case.
- A design document does not establish certification or regulatory approval.
- Safety-critical policies require accountable ownership and controlled change.
- Data retention, privacy, and audit requirements will be refined for actual jurisdictions and contracts.
- Production rollout requires security, safety, operational, and performance evidence appropriate to the deployment scope.

## 7. Assumption Management

For each material assumption, record:
- Owner.
- Current status: `Unvalidated`, `Validated`, `Rejected`, or `Superseded`.
- Evidence and validation date.
- Architectural consequences if false.
- Follow-up action and due date where needed.

## 8. Exit Criteria

An assumption must be converted into a requirement, a documented decision, or an explicit accepted uncertainty before it becomes a hard dependency for a production release.
