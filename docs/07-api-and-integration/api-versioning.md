
# API Versioning

## 1. Overview

API Versioning defines how the platform evolves its external and internal API contracts while maintaining compatibility with existing consumers.

Versioning protects operators, pilots, partners, marketplace clients, and internal services from unexpected contract changes.

## 2. Objectives

- Support controlled API evolution.
- Preserve backward compatibility where possible.
- Make breaking changes explicit.
- Enable gradual consumer migration.
- Track version adoption.
- Support independent service release cycles.
- Provide a predictable deprecation process.

## 3. Versioning Strategy

External REST APIs use explicit major versions in the URL.

Example:

`/api/v1/missions`

A breaking contract change may introduce:

`/api/v2/missions`

Minor, backward-compatible changes should not require a new major URL version.

Internal gRPC APIs use Protocol Buffers compatibility rules and controlled schema evolution.

GraphQL APIs generally evolve through additive schema changes and field deprecation rather than URL-based versions.

## 4. What Constitutes a Breaking Change?

Examples include:

- Removing an endpoint.
- Removing a response field relied upon by consumers.
- Changing a field's meaning.
- Changing a field's data type incompatibly.
- Making an optional request field mandatory.
- Changing authentication requirements incompatibly.
- Changing response semantics.
- Altering an established state-transition contract.

Changes to safety-relevant semantics must receive domain and safety review.

## 5. Backward-Compatible Changes

Examples may include:

- Adding optional request fields.
- Adding response fields when consumers tolerate unknown fields.
- Adding new endpoints.
- Adding optional query parameters.
- Adding new documented error details.
- Adding new enum values only where consumers are designed to tolerate them.

Enum additions can still break exhaustive client implementations and require compatibility assessment.

## 6. Version Lifecycle

A version may follow:

`DESIGN → ACTIVE → DEPRECATED → SUNSET → RETIRED`

Each transition requires:

- Contract owner.
- Change record.
- Consumer impact assessment.
- Release communication.
- Migration guidance.
- Monitoring plan.

## 7. Version Resolution

The API Gateway routes requests according to the explicit version.

The owning service must implement or delegate to the appropriate contract adapter.

Multiple API versions may share internal domain services, but each version must preserve its documented behavior.

## 8. Version Metadata

Maintain:

- API name.
- Major version.
- Contract specification.
- Owning service.
- Release date.
- Compatibility status.
- Deprecation date, if applicable.
- Planned sunset date, if approved.
- Supported authentication methods.
- Consumer inventory.

## 9. Internal API Versioning

Internal REST and gRPC contracts must follow the same compatibility principles.

Protocol Buffers changes should preserve field numbers and avoid incompatible changes to existing field meanings.

Deprecated fields should not be reused for unrelated purposes.

## 10. Client Compatibility

Clients should:

- Declare supported API versions.
- Avoid relying on undocumented fields.
- Tolerate additive response fields where appropriate.
- Handle unknown enum values safely.
- Track deprecation notices.
- Test against contract specifications.

## 11. Testing

- Backward compatibility tests.
- OpenAPI schema validation.
- GraphQL schema compatibility tests.
- Protocol Buffers compatibility checks.
- Consumer-driven contract tests.
- Version routing tests.
- Migration tests.

## 12. Observability

Track:

- Requests by API version.
- Active consumers by version.
- Error rates by version.
- Deprecated version traffic.
- Migration completion.
- Version-specific latency.

## 13. Design Principles

- Breaking changes require explicit major versions.
- Additive evolution is preferred.
- Contract semantics are stable and documented.
- Consumer migration is measurable.
- Retired versions are not silently repurposed.
