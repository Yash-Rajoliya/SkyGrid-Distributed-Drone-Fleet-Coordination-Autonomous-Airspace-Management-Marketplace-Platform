
# Identity and Access Management

## 1. Overview

Identity and Access Management (IAM) defines how human users, services, devices, and partner organizations are identified, authenticated, authorized, and managed throughout their lifecycle.

IAM is a platform-wide control and must be enforced consistently across APIs, applications, internal services, and operational workflows.

## 2. Objectives

- Establish trusted identities.
- Enforce least-privilege access.
- Support role- and attribute-based authorization.
- Prevent unauthorized privilege escalation.
- Manage identity lifecycle.
- Support tenant and regional restrictions.
- Maintain auditable access decisions.

## 3. Identity Categories

| Identity | Description |
|---|---|
| Operator | Manages fleets, missions, and operational activities. |
| Pilot | Operates or supervises assigned drones. |
| Regulator | Accesses approved regulatory information. |
| Partner | Represents an external organization. |
| Service Account | Represents an internal workload. |
| Drone Identity | Identifies a registered device. |
| Administrator | Performs privileged platform operations. |

Each identity type must have distinct permissions and lifecycle controls.

## 4. Human Authentication

Human authentication should use a centralized identity provider with OAuth 2.0 and OpenID Connect.

Controls include:

- Multi-factor authentication for privileged access.
- Strong password and account recovery policies.
- Short-lived access tokens.
- Refresh-token rotation.
- Session expiration.
- Session revocation.
- Risk-based authentication where supported.

## 5. Machine and Device Identity

Internal services should use workload identity rather than shared human credentials.

Drones and devices must be provisioned with unique, verifiable identities.

Partners must receive credentials scoped to their approved integration purpose.

Credentials must be revocable independently.

## 6. Authorization Model

Use RBAC for broad role permissions and ABAC for contextual access decisions.

Relevant attributes include:

- Tenant ID.
- Region ID.
- Resource ownership.
- Mission assignment.
- Pilot certification and scope.
- Operational state.
- Resource sensitivity.
- Approved time or policy constraints.

## 7. Permission Design

Permissions should represent explicit actions.

Examples:

- `fleet:read`
- `fleet:write`
- `mission:create`
- `mission:read`
- `mission:cancel`
- `airspace:read`
- `reservation:manage`
- `approval:review`
- `partner:manage`

The authoritative permission catalog must be maintained separately from application implementation details.

## 8. Privileged Access

Privileged access must be:

- Explicitly granted.
- Limited to required responsibilities.
- Protected by strong authentication.
- Time-bound where practical.
- Audited.
- Reviewed periodically.

Administrative privileges must not be granted automatically to ordinary service identities.

## 9. Access Lifecycle

Representative lifecycle:

`REQUESTED → APPROVED → PROVISIONED → ACTIVE → REVIEWED → REVOKED`

Additional states may include suspended, expired, and disabled.

Access removal must include applicable tokens, sessions, credentials, and delegated permissions.

## 10. Authorization Enforcement

The API Gateway performs initial access checks.

The owning domain service must independently enforce resource-level authorization.

A valid token does not prove that the caller may access every resource referenced in the request.

## 11. Safety-Relevant Permissions

Permissions to create or manage missions do not automatically authorize physical command execution.

Safety-relevant operations must additionally pass the applicable:

- Mission state validation.
- Airspace checks.
- Deterministic safety policy.
- Human approval requirements.
- Command authorization.
- Command signing.

## 12. Access Reviews

Review:

- Human user permissions.
- Privileged accounts.
- Service identities.
- Partner credentials.
- Dormant accounts.
- Expired certifications.
- Cross-region access.
- Emergency access grants.

## 13. Audit

Record identity creation, authentication, authorization, permission changes, role assignments, access reviews, and revocation events.

## 14. Testing

- Authentication tests.
- Token validation tests.
- RBAC and ABAC tests.
- Tenant and regional access tests.
- Privilege escalation tests.
- Session revocation tests.
- Service identity tests.
- Access lifecycle tests.

## 15. Design Principles

- Every principal has a distinct identity.
- Access is least-privilege and resource-scoped.
- Identity lifecycle is controlled.
- Authorization is enforced by the owning service.
- Safety authority is independent of ordinary application permissions.
