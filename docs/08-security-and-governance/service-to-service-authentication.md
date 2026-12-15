
# Service-to-Service Authentication

## 1. Overview

Service-to-Service Authentication defines how internal platform workloads establish and verify identity when communicating with one another.

The platform uses a zero-trust approach: network location alone does not establish trust.

## 2. Objectives

- Authenticate every internal workload.
- Prevent service impersonation.
- Restrict lateral movement.
- Enforce service-level authorization.
- Support regional service boundaries.
- Enable credential rotation.
- Preserve traceable service identities.

## 3. Workload Identity

Each service instance or workload must receive an identity from an approved workload identity system.

Identity attributes may include:

- Service name.
- Workload identity.
- Environment.
- Region.
- Namespace.
- Deployment or workload reference.
- Approved service permissions.

Shared static credentials across unrelated services should be avoided.

## 4. Authentication Mechanisms

Supported mechanisms may include:

- Mutual TLS.
- Short-lived workload identity tokens.
- Cloud-native workload identity.
- Scoped service credentials.

Selection depends on the communication boundary and deployment environment.

## 5. Mutual TLS

Where mutual TLS is used:

1. The client presents its certificate.
2. The server validates the client certificate.
3. The client validates the server certificate.
4. Both parties establish an authenticated channel.
5. Application authorization evaluates the requested operation.

Certificate validity alone does not grant unrestricted service access.

## 6. Service Authorization

Authorization policies should define:

- Calling service.
- Target service.
- Allowed RPC or API methods.
- Resource scope.
- Tenant and region context.
- Environment.
- Additional domain restrictions.

Example:

A route-planning service may read approved airspace data and submit route candidates, but must not independently authorize flight execution.

## 7. Regional Boundaries

Regional workloads should use region-scoped identities and permissions.

Cross-region communication must use explicitly approved service interfaces and data-sharing policies.

A global control-plane identity must not implicitly grant unrestricted access to every regional database.

## 8. Credential Lifecycle

Workload credentials should be:

- Automatically provisioned where possible.
- Short-lived where supported.
- Rotated before expiry.
- Revocable.
- Protected from logs and application output.
- Restricted to approved workloads.

## 9. Network Controls

Combine workload authentication with:

- Kubernetes network policies.
- Service mesh policies where deployed.
- Private service endpoints.
- Ingress and egress restrictions.
- Security group controls.

Network controls complement identity checks; they do not replace them.

## 10. Failure Handling

If workload identity cannot be verified, the request must be rejected.

Expired, revoked, or incorrectly scoped credentials must not be accepted.

Authentication infrastructure failures must not result in implicit trust.

## 11. Observability

Record:

- Workload authentication failures.
- Certificate validation errors.
- Token validation errors.
- Unauthorized service calls.
- Cross-region access attempts.
- Credential rotation events.

## 12. Testing

- Mutual TLS validation.
- Certificate expiry and revocation.
- Workload identity propagation.
- Service authorization.
- Regional boundary enforcement.
- Credential rotation.
- Network policy enforcement.
- Compromised workload simulation.

## 13. Design Principles

- Network presence is not identity.
- Every workload is independently authenticated.
- Authentication and authorization are separate.
- Service permissions are scoped.
- Regional boundaries are enforced.
- Credential failure results in rejection.
