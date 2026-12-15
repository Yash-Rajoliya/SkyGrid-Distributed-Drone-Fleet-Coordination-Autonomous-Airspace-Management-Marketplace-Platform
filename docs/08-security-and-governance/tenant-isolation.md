
# Tenant Isolation

## 1. Overview

Tenant Isolation ensures that each customer, fleet operator, partner, or organization can access only the resources and data authorized for its tenant.

Isolation must be enforced across APIs, domain services, databases, caches, event streams, object storage, analytics, and operational tooling.

## 2. Objectives

- Prevent cross-tenant data exposure.
- Prevent unauthorized cross-tenant modification.
- Isolate tenant workloads where required.
- Preserve tenant-specific authorization.
- Support controlled administrative access.
- Maintain auditable tenant boundaries.

## 3. Tenant Identity

Each tenant must have a stable platform identifier.

Tenant context should be derived from authenticated identity and validated against the requested resource.

A caller-supplied tenant identifier must never be treated as sufficient proof of tenant membership.

## 4. Isolation Layers

| Layer | Isolation Control |
|---|---|
| API Gateway | Identity-derived tenant context. |
| Domain Service | Resource-level tenant authorization. |
| PostgreSQL | Tenant-aware queries and optional row-level security. |
| PostGIS | Tenant-scoped spatial access. |
| Redis | Tenant-scoped keys and access boundaries. |
| Kafka | Topic, ACL, and message-level tenant controls. |
| S3 | Tenant-scoped object access and policies. |
| OpenSearch | Tenant-aware index or document filtering. |
| Logs and Analytics | Tenant access restrictions and data minimization. |

## 5. Application Enforcement

Every resource operation must validate tenant ownership.

Services must not rely only on client-provided resource IDs.

Tenant context should be propagated through authenticated service requests and validated at each owning boundary.

## 6. Database Isolation

Possible strategies include:

- Shared database with tenant discriminator.
- Schema-per-tenant.
- Database-per-tenant.
- Dedicated infrastructure for higher-isolation deployments.

Selection depends on scale, compliance, cost, and operational requirements.

For shared tables:

- Include tenant identifiers where applicable.
- Enforce tenant-scoped access patterns.
- Use database row-level security where appropriate.
- Test for missing tenant predicates.
- Restrict direct database access.

## 7. Cache Isolation

Cache keys must include the relevant tenant scope.

Example:

`tenant:{tenantId}:mission:{missionId}`

Cache authorization must account for identity, tenant, resource version, and data freshness.

Shared cache entries must not expose one tenant's data to another.

## 8. Event Isolation

Events should carry tenant context where applicable.

Consumers must validate tenant scope before processing.

Kafka topic ACLs, consumer permissions, and message filtering should be aligned with the platform's isolation model.

## 9. Object Storage

Object keys and access policies must enforce tenant boundaries.

Pre-signed URLs must be scoped, time-limited, and generated only after authorization.

## 10. Regional Isolation

Tenant data may be assigned to a home region according to deployment policy.

Cross-region access and replication must be explicitly authorized.

Regional placement must not be inferred solely from an untrusted request parameter.

## 11. Administrative Access

Platform administrators may require controlled cross-tenant support access.

Such access must be:

- Explicitly authorized.
- Justified.
- Time-limited where practical.
- Audited.
- Restricted to the minimum required data.

## 12. Testing

- Cross-tenant read attempts.
- Cross-tenant write attempts.
- Identifier substitution.
- Cache-key collision tests.
- Event-consumer isolation.
- Object-storage access tests.
- GraphQL resolver isolation.
- Regional boundary tests.
- Administrative access tests.

## 13. Monitoring

Track:

- Cross-tenant authorization denials.
- Tenant context mismatches.
- Unexpected access patterns.
- Tenant-specific resource consumption.
- Isolation policy violations.

## 14. Design Principles

- Tenant identity comes from authenticated context.
- Resource ownership is verified by the owning service.
- Every storage and messaging layer has an isolation strategy.
- Administrative access is controlled and auditable.
- Isolation is tested continuously.
