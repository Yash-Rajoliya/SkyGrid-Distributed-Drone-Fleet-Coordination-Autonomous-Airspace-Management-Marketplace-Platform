
# Threat Model

## 1. Overview

The threat model identifies security risks affecting platform users, services, devices, data, integrations, and operational workflows.

Threat modeling is performed during architecture design and revisited when introducing new services, trust relationships, external integrations, or safety-relevant capabilities.

## 2. Security Objectives

The model evaluates threats against:

- Confidentiality.
- Integrity.
- Availability.
- Authenticity.
- Accountability.
- Privacy.
- Operational safety.

## 3. Assets

| Asset | Security Concern |
|---|---|
| User identities | Account takeover and impersonation. |
| Service identities | Unauthorized internal access. |
| Drone credentials | Device impersonation. |
| Command signing keys | Unauthorized command signing. |
| Mission records | Unauthorized modification. |
| Airspace data | Tampering or stale information. |
| Telemetry | Spoofing and manipulation. |
| Tenant data | Cross-tenant disclosure. |
| API credentials | Unauthorized integration access. |
| Audit records | Tampering or deletion. |
| Build artifacts | Supply-chain compromise. |
| Cryptographic keys | Disclosure or misuse. |

## 4. Threat Actors

Potential threat actors include:

- External attackers.
- Malicious or compromised users.
- Compromised partner systems.
- Compromised drones or devices.
- Malicious insiders.
- Compromised dependencies.
- Attackers controlling build infrastructure.
- Opportunistic automated scanners.

## 5. Attack Surfaces

- Public APIs.
- Authentication endpoints.
- Webhook endpoints.
- Partner integrations.
- Internal service communication.
- Drone communication channels.
- Command delivery infrastructure.
- Data stores and event brokers.
- CI/CD pipelines.
- Administrative consoles.
- Observability and audit systems.

## 6. Threat Categories

| Category | Example | Mitigation |
|---|---|---|
| Spoofing | Impersonated user or drone. | Strong identity and credential verification. |
| Tampering | Modified mission or command payload. | Authorization, integrity protection, signatures. |
| Repudiation | Denial of an administrative action. | Correlated tamper-evident audit records. |
| Information Disclosure | Cross-tenant data access. | Tenant isolation and resource authorization. |
| Denial of Service | API or event-processing exhaustion. | Rate limits, quotas, backpressure, isolation. |
| Elevation of Privilege | Excessive service permissions. | Least privilege and continuous access review. |

## 7. Safety-Relevant Threats

Additional threats include:

- Unauthorized mission activation.
- Replay of previously valid commands.
- Manipulated telemetry.
- Stale airspace information.
- Compromised command-signing identity.
- Unauthorized route modification.
- Loss of mission ownership fencing.
- Bypass of human takeover or emergency preemption.

These threats require domain-specific controls beyond ordinary API security.

## 8. Threat Analysis Process

For each system component:

1. Identify assets.
2. Identify trust boundaries.
3. Document data flows.
4. Identify threat actors.
5. Enumerate abuse cases.
6. Evaluate likelihood and impact.
7. Identify preventive controls.
8. Identify detection controls.
9. Define recovery actions.
10. Assign a risk owner.
11. Track remediation and residual risk.

## 9. Risk Classification

Risk assessment should consider:

- Exploitability.
- Exposure.
- Required privileges.
- Data sensitivity.
- Operational impact.
- Safety impact.
- Detectability.
- Recovery complexity.

Risk acceptance must be documented and approved by the appropriate owner.

## 10. Example Abuse Cases

### Unauthorized Command

An attacker obtains a valid API token but attempts an operation outside the identity's permissions.

Controls: resource-level authorization, mission ownership validation, command gateway enforcement.

### Command Replay

An attacker retransmits an older signed command.

Controls: command identifiers, sequence validation, expiry, mission fencing, replay protection.

### Tenant Data Exposure

A request manipulates resource identifiers to access another tenant's mission.

Controls: tenant context validation at the owning service, scoped database access, isolation testing.

### Compromised Dependency

A malicious dependency introduces unauthorized code into a service.

Controls: dependency pinning, scanning, provenance, signed artifacts, controlled releases.

## 11. Security Testing

- Static application security testing.
- Dynamic application security testing.
- Dependency scanning.
- Infrastructure-as-code scanning.
- Container image scanning.
- Penetration testing.
- Adversarial abuse-case testing.
- Security chaos exercises.

## 12. Continuous Review

Threat models must be revisited after:

- New trust boundaries.
- New external integrations.
- Authentication changes.
- New command types.
- Major architecture changes.
- Significant security incidents.
- Material changes in regulatory obligations.

## 13. Design Principles

- Threats are evaluated at trust boundaries.
- Safety-related abuse cases receive explicit treatment.
- Risk ownership is documented.
- Mitigations are testable.
- Residual risk requires approval.
