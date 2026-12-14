
# Authentication and Authorization

## 1. Overview

Authentication and Authorization define how users, devices, services, and external partners establish identity and obtain permission to access platform capabilities.

Authentication verifies identity. Authorization determines which actions an authenticated identity may perform.

Both controls apply to external APIs and internal service communication.

## 2. Objectives

- Verify caller identity.
- Enforce least-privilege access.
- Isolate tenants and regions.
- Protect sensitive operational resources.
- Support human and machine identities.
- Provide auditable access decisions.
- Prevent privilege escalation.
- Enforce domain-specific permissions.

## 3. Supported Identity Types

| Identity | Description |
|---|---|
| Operator | Human user managing fleet and missions. |
| Pilot | Human user operating or supervising drones. |
| Regulator | Authorized user accessing regulatory information. |
| Partner | External organization integrating with the platform. |
| Service Account | Identity used by an internal service. |
| Drone Identity | Registered device identity used for approved communication. |
| Platform Administrator | Privileged platform operations identity. |

Identity types must not be interchangeable merely because they share an authentication mechanism.

## 4. Authentication

Human users authenticate through the platform identity provider using approved OAuth 2.0 / OpenID Connect flows.

Depending on risk and policy, authentication may require:

- Multi-factor authentication.
- Strong session management.
- Device or client verification.
- Short-lived access tokens.
- Refresh-token rotation.
- Session revocation.

Machine identities should use approved workload identity, mutual TLS, or scoped client credentials.

Long-lived static credentials should be avoided.

## 5. Token Validation

Services must validate:

- Token signature.
- Issuer.
- Audience.
- Expiration.
- Not-before time.
- Required scopes.
- Relevant identity claims.

Tokens must be rejected if required validation cannot be completed.

## 6. Authorization Model

The platform supports role-based and attribute-based access control.

RBAC defines broad responsibilities.

ABAC evaluates contextual attributes such as:

- Tenant.
- Region.
- Resource ownership.
- Mission assignment.
- Pilot certification.
- Operational state.
- Resource sensitivity.
- Time or policy restrictions.

## 7. Permission Examples

| Capability | Example Permission |
|---|---|
| View fleet | `fleet:read` |
| Update fleet metadata | `fleet:write` |
| View mission | `mission:read` |
| Create mission | `mission:create` |
| Cancel mission | `mission:cancel` |
| View airspace | `airspace:read` |
| Manage reservations | `airspace:reservation:manage` |
| Review approval | `approval:review` |
| Manage partner integration | `partner:manage` |

Permission names are illustrative; service contracts must define the authoritative permission catalog.

## 8. Resource-Level Authorization

Authorization must be evaluated against the requested resource.

A valid token does not imply access to every fleet, pilot, mission, or regional resource.

The owning service must validate:

- Tenant ownership.
- Resource ownership.
- Region scope.
- Action permission.
- Resource state.
- Applicable domain policy.

## 9. Service-to-Service Authentication

Internal service calls must use authenticated workload identities.

Controls include:

- Mutual TLS where applicable.
- Workload identity.
- Scoped service permissions.
- Service identity verification.
- Credential rotation.
- Network policy enforcement.

Trust must not be based solely on network location.

## 10. Drone and Device Authentication

Drone identities must be provisioned through an approved device registration process.

Device communication must validate the registered identity and applicable credential state.

A device identity does not independently authorize mission execution or command acceptance.

## 11. Authorization for Safety-Relevant Operations

High-impact operations require additional domain validation.

For example, a user permission to create a mission does not automatically grant permission to activate a flight route.

Operational actions must still pass:

- Mission state validation.
- Airspace and reservation checks.
- Deterministic safety validation.
- Applicable human approval.
- Command authorization.
- Command signing.

## 12. Failure Handling

Authentication or authorization failures must fail closed.

Responses must avoid revealing sensitive information about resources the caller is not permitted to access.

Expired, invalid, revoked, or insufficiently scoped credentials must not be accepted.

## 13. Audit

Record relevant security events:

- Authentication success and failure.
- Token validation failures.
- Authorization decisions.
- Privilege changes.
- Credential issuance and revocation.
- Sensitive resource access.
- Administrative operations.

Audit records should include identity, action, resource reference, decision, timestamp, and correlation ID.

## 14. Testing

- Token signature and expiry tests.
- Issuer and audience validation tests.
- Role and permission tests.
- Tenant isolation tests.
- Regional access tests.
- Resource ownership tests.
- Privilege escalation tests.
- Service identity tests.
- Credential revocation tests.

## 15. Design Principles

- Authentication and authorization are separate.
- Least privilege is mandatory.
- Resource-level checks occur at the owning service.
- Machine identities are independently verifiable.
- Safety authorization is not replaced by API permissions.
- Access decisions are auditable.
