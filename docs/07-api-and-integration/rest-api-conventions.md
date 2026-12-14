
# REST API Conventions

## 1. Overview

REST API Conventions define the resource-oriented HTTP interface standards used by the platform.

REST APIs are primarily intended for external consumers, web applications, mobile applications, and partner integrations.

## 2. Resource Naming

Use plural nouns for collection resources.

Examples:

- `/api/v1/fleets`
- `/api/v1/drones`
- `/api/v1/pilots`
- `/api/v1/missions`
- `/api/v1/airspace-zones`
- `/api/v1/reservations`

Use nested resources only when the parent-child relationship is meaningful and stable.

Example:

`/api/v1/fleets/{fleetId}/drones`

Avoid exposing internal database table names.

## 3. HTTP Methods

| Method | Purpose |
|---|---|
| GET | Retrieve a resource or collection. |
| POST | Create a resource or initiate an operation. |
| PUT | Replace a resource representation. |
| PATCH | Partially update a resource. |
| DELETE | Delete or deactivate a resource where permitted. |

The semantics of destructive operations must be explicitly documented.

## 4. Resource Identifiers

Use stable opaque resource identifiers.

Examples:

- `fleetId`
- `droneId`
- `missionId`
- `pilotId`
- `reservationId`

Identifiers must not expose sensitive internal database structure.

## 5. Request and Response Formats

JSON is the default representation for external REST APIs.

Use:

- `application/json` for standard request and response payloads.
- Explicit content types for file uploads and specialized payloads.
- UTC timestamps in ISO 8601 format.
- Explicit units for physical quantities.

Coordinates should specify their coordinate reference system where ambiguity is possible.

Altitude values must identify their datum or reference convention.

## 6. Field Naming

Use consistent camelCase field names in JSON.

Example:

```json
{
  "missionId": "mission-123",
  "fleetId": "fleet-456",
  "createdAt": "2026-12-15T10:00:00Z",
  "status": "PENDING"
}
```

Enum values must be documented and clients should tolerate unknown values where practical.

## 7. HTTP Status Codes

Use standard HTTP status codes and the shared platform Error Model.

Successful creation should normally return `201 Created`.

Long-running workflows may return `202 Accepted`.

## 8. Filtering and Sorting

Use query parameters for filtering and sorting.

Example:

`GET /api/v1/missions?status=ACTIVE&regionId=region-1`

Example:

`GET /api/v1/drones?sort=createdAt:desc`

Supported fields and operators must be explicitly documented.

## 9. Pagination

Collection endpoints should use the pagination conventions documented in `pagination-and-filtering.md`.

Large unbounded collection responses are prohibited.

## 10. Conditional Requests

Use ETags or resource version fields for optimistic concurrency where appropriate.

A conditional update may use:

`If-Match: "resource-version-12"`

If the resource changed since the client's version, return `412 Precondition Failed` or the documented conflict response.

## 11. Idempotency

Mutating operations that may be retried should support idempotency keys where appropriate.

See `idempotency-keys.md`.

## 12. Asynchronous Workflows

Long-running operations should return a stable operation or resource reference.

Example:

```json
{
  "operationId": "operation-123",
  "status": "ACCEPTED",
  "statusUrl": "/api/v1/operations/operation-123"
}
```

The API must clearly distinguish accepted, running, completed, failed, and indeterminate outcomes where applicable.

## 13. Security

REST endpoints must enforce:

- Authentication.
- Authorization.
- Input validation.
- Tenant isolation.
- Rate limiting.
- Request size limits.
- Sensitive-field protection.
- Audit requirements.

## 14. API Documentation

Use OpenAPI specifications for REST API contracts.

Each endpoint should document:

- Purpose.
- Owning service.
- HTTP method and path.
- Authentication requirements.
- Required permissions.
- Request schema.
- Response schema.
- Status codes.
- Error codes.
- Idempotency behavior.
- Rate-limit behavior.

## 15. Testing

- OpenAPI validation.
- Request and response contract tests.
- Status code tests.
- Validation tests.
- Authentication and authorization tests.
- Pagination tests.
- Idempotency tests.
- Compatibility tests.

## 16. Design Principles

- Resource-oriented paths.
- Consistent HTTP semantics.
- Explicit units and timestamps.
- Bounded collection responses.
- Documented asynchronous behavior.
- Stable machine-readable errors.
