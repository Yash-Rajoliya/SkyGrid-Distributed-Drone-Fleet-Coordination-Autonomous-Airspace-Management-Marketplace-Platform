
# API Catalog

## 1. Purpose

This catalog inventories the proposed external and internal API surfaces. It is a logical inventory, not a complete OpenAPI or Protobuf specification.

Exact paths, request schemas, response schemas, error codes, authentication scopes, and compatibility guarantees must be defined in version-controlled API contracts before implementation consumers depend on them.

## 2. API conventions

- Use HTTPS for external REST APIs.
- Use REST/JSON for resource-oriented public operations where appropriate.
- Use gRPC/Protobuf for internal service interactions when the latency, typing, or streaming requirements justify it.
- Use GraphQL only where client-specific data composition provides a clear benefit; it is not the default interface for command execution.
- Version public contracts deliberately and document compatibility expectations.
- Validate all input at the trust boundary.
- Enforce authorization in the service that owns the operation.
- Use stable identifiers, explicit timestamps, pagination, and consistent error formats.
- Require idempotency for retriable operations that create or modify important resources.
- Avoid exposing internal database schemas directly through APIs.

## 3. Proposed API inventory

The paths below are illustrative naming conventions and remain subject to formal contract review.

| API domain | Example resource surface | Representative operations | Important controls |
|---|---|---|---|
| Identity | `/v1/tenants`, `/v1/users` | Read or administer tenant/user metadata | Strong authorization, tenant isolation, audit |
| Fleet | `/v1/drones`, `/v1/fleets` | Register drone, inspect capabilities, manage membership | Identity verification, lifecycle guards |
| Pilot | `/v1/pilots`, `/v1/certifications` | Read eligibility, update certification, inspect availability | Role and certification checks |
| Airspace | `/v1/airspace-zones`, `/v1/corridors` | Query zones and restrictions | Spatial validation, jurisdiction-aware access |
| Airspace reservations | `/v1/airspace-reservations` | Request, confirm, cancel, or inspect reservations | Concurrency control, expiry, idempotency |
| Marketplace | `/v1/listings`, `/v1/quotes`, `/v1/reservations` | Browse listings, quote prices, create reservations | Commercial policy, idempotency |
| Payments | `/v1/payment-intents`, `/v1/refunds` | Initiate and inspect payment operations | Provider reconciliation, authorization, audit |
| Missions | `/v1/missions` | Create, validate, assign, inspect, cancel missions | State guards, ownership, authorization |
| Planning | `/v1/missions/{id}/plans` | Request candidate plan or retrieve a version | Bounded computation, versioning, policy constraints |
| Conflicts | `/v1/conflicts` | Inspect conflict assessments and resolutions | Freshness, access control, audit |
| Operating modes | `/v1/missions/{id}/operating-mode` | Request an authorized mode transition | Explicit transition guards and audit |
| Takeover | `/v1/missions/{id}/takeover` | Request takeover or report control state | High-priority authorization and race handling |
| Commands | `/v1/missions/{id}/commands` | Submit an eligible command or inspect command status | Safety gate, signing, expiry, sequence |
| Telemetry | `/v1/telemetry` or a streaming interface | Submit telemetry batches or stream observations | Authentication, schema validation, rate controls |
| Operations | `/v1/health`, `/v1/ready` | Health and readiness probes | Avoid exposing sensitive internals |
| Audit | `/v1/audit-records` | Search authorized audit records | Least privilege, tamper resistance, retention |

## 4. API operation requirements

For each operation, the formal contract must define:

- Operation identifier and owning service.
- HTTP method/path or RPC method.
- Authentication requirements and authorization scopes.
- Request and response schemas.
- Validation rules and state-transition guards.
- Idempotency behavior.
- Timeout and retry expectations.
- Error taxonomy and safe client behavior.
- Rate limits and pagination where applicable.
- Audit events and sensitive-field handling.
- Compatibility and deprecation policy.

## 5. Error semantics

Use a stable error envelope with a machine-readable code, human-readable summary, correlation identifier, and structured field details where appropriate.

Distinguish validation failures, authorization failures, conflicts, rate limiting, dependency failures, timeouts, and unknown operation outcomes. Do not expose secrets, internal stack traces, signing material, or sensitive operational data in client-facing errors.

## 6. Command API restrictions

A command API must not be treated as a generic proxy to the drone. Command submission is subject to command-class policy, caller authorization, mission ownership, applicable safety evaluation, expiry, sequence validation, and integrity protection.

A successful API response may indicate that a command was accepted for processing; it must not imply physical execution unless the contract explicitly defines and proves that outcome.

## 7. Event/API distinction

APIs express requests or queries. Events report facts or domain transitions. A successful API call does not guarantee that all asynchronous consumers have completed their work. API responses and event schemas must agree on identifiers and state semantics.

## 8. Contract lifecycle

API contracts must be reviewed, versioned, tested, and published with their implementation. Breaking changes require a migration strategy, a deprecation period where feasible, and updates to dependent services and documentation.
