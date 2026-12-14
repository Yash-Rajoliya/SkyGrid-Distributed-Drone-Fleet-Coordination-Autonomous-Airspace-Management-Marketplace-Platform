
# GraphQL API Conventions

## 1. Overview

GraphQL provides a flexible query interface for applications that need to retrieve related platform data through a unified API.

It is primarily intended for application-facing data aggregation, dashboards, and client-specific read workflows.

GraphQL does not replace domain service ownership or authorize unrestricted access to underlying resources.

## 2. Objectives

- Reduce client-side request aggregation.
- Provide typed schemas.
- Support flexible resource queries.
- Centralize application-facing data composition.
- Preserve service-level authorization.
- Prevent expensive or abusive query execution.
- Maintain schema compatibility.

## 3. Architecture

The GraphQL Gateway exposes a unified schema while delegating data access to owning services.

Typical data sources include:

- Fleet Management Service.
- Mission Service.
- Pilot Management Service.
- Airspace Service.
- Marketplace Service.
- Telemetry Query Service.
- Regional Operations Services.

Resolvers must use documented service contracts rather than directly accessing another service's database.

## 4. Schema Design

Use domain-oriented types and descriptive field names.

Example:

```graphql
type Mission {
  id: ID!
  status: MissionStatus!
  regionId: ID!
  fleetId: ID
  createdAt: DateTime!
}

enum MissionStatus {
  PENDING
  PLANNING
  APPROVED
  ACTIVE
  COMPLETED
  FAILED
  CANCELLED
}
```

The enum is illustrative. The authoritative mission state catalog defines the actual lifecycle and allowed transitions.

## 5. Queries

Queries retrieve data and must not produce operational side effects.

Example:

```graphql
query GetMission($missionId: ID!) {
  mission(id: $missionId) {
    id
    status
    regionId
    createdAt
  }
}
```

Queries must enforce resource-level authorization.

## 6. Mutations

Mutations represent explicit state-changing operations.

Example:

```graphql
mutation CreateMission($input: CreateMissionInput!) {
  createMission(input: $input) {
    missionId
    status
    operationId
  }
}
```

Mutations must delegate to the owning domain service and preserve its validation and state-transition rules.

A GraphQL mutation must not bypass mission authorization, airspace validation, safety checks, or command controls.

## 7. Resolver Design

Resolvers should:

- Validate arguments.
- Enforce access control.
- Delegate to owning services.
- Propagate correlation identifiers.
- Apply request deadlines.
- Normalize errors.
- Avoid hidden side effects.

Resolvers should remain thin and should not duplicate domain logic.

## 8. N+1 Query Prevention

Use batching and request-scoped data loaders where appropriate.

Batching must preserve authorization boundaries and must not mix data across tenants or regions.

## 9. Query Complexity Controls

The GraphQL Gateway should enforce:

- Maximum query depth.
- Query complexity limits.
- Request size limits.
- Execution deadlines.
- Resolver concurrency limits.
- Pagination requirements.
- Rate limits.

Introspection availability should follow environment and security policy.

## 10. Pagination

Connection-style pagination is recommended for large collections.

Example:

```graphql
type MissionConnection {
  edges: [MissionEdge!]!
  pageInfo: PageInfo!
}

type MissionEdge {
  cursor: String!
  node: Mission!
}

type PageInfo {
  hasNextPage: Boolean!
  endCursor: String
}
```

Cursors should be opaque and validated by the server.

## 11. Error Handling

GraphQL responses may contain both `data` and `errors`.

Clients must inspect the `errors` field and must not assume that an HTTP success status means every resolver succeeded.

Errors should use stable machine-readable extension codes.

Sensitive internal details must be removed.

## 12. Subscription Policy

Subscriptions may be used for approved real-time application updates.

They should use authenticated connections and enforce:

- Tenant isolation.
- Resource authorization.
- Connection limits.
- Event filtering.
- Backpressure.
- Reconnection behavior.

High-volume telemetry streams should generally use dedicated streaming infrastructure rather than unrestricted GraphQL subscriptions.

## 13. Caching

Caching must account for:

- Caller identity.
- Tenant and region scope.
- Resource version.
- Authorization changes.
- Data freshness requirements.

Sensitive or authorization-dependent responses must not be shared across incompatible callers.

## 14. Schema Evolution

Prefer additive schema changes.

Use explicit deprecation annotations when replacing fields.

Breaking changes require consumer impact analysis and a migration plan.

## 15. Observability

Track:

- Query volume.
- Query complexity.
- Resolver latency.
- Resolver error rate.
- Data loader efficiency.
- Authorization failures.
- Subscription count.
- Query timeout frequency.

## 16. Testing

- Schema validation tests.
- Resolver contract tests.
- Authorization tests.
- N+1 query tests.
- Complexity limit tests.
- Partial error tests.
- Pagination tests.
- Schema compatibility tests.

## 17. Design Principles

- GraphQL composes data, not domain authority.
- Queries are read-oriented.
- Mutations delegate to owning services.
- Query complexity is bounded.
- Authorization applies at resource level.
- Schema evolution is controlled.
