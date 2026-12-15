
# Security and Governance

## 1. Overview

This directory documents the security architecture, governance controls, identity boundaries, cryptographic protections, privacy requirements, and software security practices for the Drone Fleet Coordination and Airspace Marketplace platform.

Security is implemented as a cross-cutting platform capability. It applies to human users, drones, internal services, external partners, data stores, APIs, deployment infrastructure, and operational workflows.

## 2. Documentation Index

| Document | Purpose |
|---|---|
| `security-architecture.md` | Overall security architecture and trust boundaries. |
| `threat-model.md` | Threat identification, attack surfaces, and mitigations. |
| `identity-and-access-management.md` | Identity lifecycle, authentication, and authorization. |
| `service-to-service-authentication.md` | Internal workload identity and service authentication. |
| `tenant-isolation.md` | Tenant-level data and execution isolation. |
| `command-signing.md` | Cryptographic protection of operational commands. |
| `encryption.md` | Encryption in transit and at rest. |
| `key-management.md` | Cryptographic key lifecycle and protection. |
| `secrets-management.md` | Application secrets and credential lifecycle. |
| `data-classification.md` | Data sensitivity classification and handling. |
| `privacy-and-pii.md` | Personal information protection and privacy controls. |
| `retention-and-deletion.md` | Data retention, archival, and deletion. |
| `audit-logging.md` | Security and operational audit records. |
| `compliance-boundaries.md` | Compliance responsibilities and control boundaries. |
| `software-supply-chain-security.md` | Dependency, build, artifact, and provenance security. |
| `vulnerability-management.md` | Vulnerability discovery, prioritization, and remediation. |

## 3. Security Principles

- Zero-trust service communication.
- Least-privilege access.
- Strong identity verification.
- Explicit tenant and regional boundaries.
- Encryption in transit and at rest.
- Secure cryptographic key lifecycle.
- Tamper-evident audit records.
- Defense in depth.
- Secure software supply chain.
- Privacy by design.
- Deterministic safety enforcement.
- Human oversight for policy-defined high-risk operations.

## 4. Platform Security Boundaries

Security controls apply across:

1. User and partner access.
2. API gateway and integration boundaries.
3. Internal service communication.
4. Regional control and data planes.
5. Drone and device communication.
6. Data storage and event infrastructure.
7. Command authorization and signing.
8. CI/CD and deployment infrastructure.
9. Monitoring, audit, and incident response.

## 5. Operational Safety Boundary

AI-generated recommendations are advisory.

AI components cannot bypass deterministic safety validation, authorization, command signing, mission ownership, human approval requirements, or emergency preemption.

A valid cryptographic signature proves that a command was signed by an authorized signing identity. It does not independently prove that the command is safe or operationally permissible.

## 6. Governance

Security policies, retention schedules, access rules, cryptographic parameters, and compliance obligations must be approved by their designated owners.

Deployment-specific values must be defined through controlled configuration and policy rather than assumed to be universal platform constants.

## 7. Related Documentation

Refer to:

- `docs/02-architecture/`
- `docs/03-data/`
- `docs/04-distributed-systems/`
- `docs/05-domain-specific/safety/`
- `docs/05-domain-specific/operating-modes/`
- `docs/07-api-and-integration/`
- `docs/13-infrastructure-and-deployment/`
- `docs/14-operations/`
- `docs/17-disaster-recovery/`
