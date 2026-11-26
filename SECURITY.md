
---

## `SECURITY.md`

```markdown
# Security Policy

Security is a core architectural requirement of the Drone Fleet Coordination & Airspace Marketplace.

This project handles sensitive operational data and potentially safety-critical commands. Security issues affecting identity, authorization, command integrity, autonomous execution, or flight safety should be treated as high priority.

---

## 1. Supported Versions

Security fixes are prioritized for the latest development version.

| Version | Supported |
|---|---|
| Latest development version | Yes |
| Older development versions | Best effort |
| Unmaintained versions | No |

---

## 2. Security Architecture

The platform uses defense in depth.

```text
Identity
   |
Authentication
   |
Authorization
   |
Policy Evaluation
   |
Safety Validation
   |
Command Signing
   |
Device Authentication
   |
Command Execution
   |
Telemetry Verification
   |
Audit

No individual component should be trusted to enforce the entire security boundary.
3. Identity
Human Identities
Human users authenticate using an OIDC/OAuth2-compatible identity provider.

Privileged operations should require strong authentication and MFA.
Drone Identity
Every production drone should have a unique cryptographic identity.

Expected mechanisms include:
- Device certificates
- Mutual TLS
- Certificate rotation
- Device revocation
- Hardware-backed key storage where supported
A drone identity must not be shared across physical aircraft.
4. Authorization
Authorization uses least privilege.

Representative boundaries:
Organization
    |
    +-- Fleet
          |
          +-- Drone
          |
          +-- Mission

Users should only access resources within their authorized scope.

Authorization should consider:
- Organization
- Role
- Fleet ownership
- Drone assignment
- Mission assignment
- Region
- Regulatory scope
- Operational mode
5. Autonomous Authorization
Autonomous execution requires explicit authorization.

The autonomy engine must not obtain unrestricted authority merely because a mission is configured for autonomous operation.

The execution path is:
Autonomy Decision
        |
        v
Mission Policy
        |
        v
Safety Engine
        |
        v
Authorization
        |
        v
Command Signing
        |
        v
Execution

6. Command Security
Flight-related commands must protect against:
- Replay
- Tampering
- Unauthorized execution
- Stale commands
- Duplicate commands
- Command reordering
Commands should include concepts such as:
commandId
missionId
droneId
sequence
issuedAt
expiresAt
authorizationContext
signature

Command consumers must reject stale or invalid commands.

7. Human Takeover Security
Human takeover is a privileged operation.

The system should validate:
1. User identity
2. User authorization
3. Fleet ownership
4. Mission ownership
5. Drone assignment
6. Command validity
7. Command freshness
8. Command priority
9. Safety constraints
Every takeover should produce an audit record.

8. Data Protection
Sensitive information should be encrypted:
In Transit
Use TLS/mTLS for service and device communication.
At Rest
Use encryption for:
- PostgreSQL
- Redis where appropriate
- Object storage
- Backups
- Kafka storage
- Search indexes
Production encryption keys must be managed using an appropriate cloud key-management solution.

9. Secrets
Secrets must never be committed to source control.

Examples:
API keys
Passwords
Private keys
Device credentials
OAuth client secrets
Cloud credentials
Database credentials
Signing keys

Use environment injection, secret-management systems, or workload identity.

The .env.example file must only contain placeholders.

10. AI Security
AI and optimization systems introduce additional attack surfaces.

Threats include:
- Prompt injection
- Malicious planning inputs
- Model manipulation
- Model poisoning
- Unsafe recommendations
- Adversarial telemetry
- Model drift
- Dependency compromise
AI output must never bypass deterministic safety controls.

11. Telemetry Security
Telemetry should be validated before entering safety-sensitive workflows.

Validation should consider:
- Device identity
- Timestamp
- Sequence
- Signature where applicable
- Geographic plausibility
- Velocity limits
- Altitude plausibility
- Duplicate detection
- Schema validity
Malformed telemetry must not directly drive safety-critical commands.

12. Audit Logging
Security-sensitive actions should be auditable.

Examples:
- Login
- Privilege changes
- Fleet access
- Mission creation
- Mission cancellation
- Autonomy enablement
- Human takeover
- Emergency commands
- Safety overrides
- Policy changes
- Device enrollment
- Device revocation
- Command rejection
- Command execution
Audit records should be immutable or protected against unauthorized modification.

13. Dependency Security
Dependencies should be:
- Version controlled
- Regularly updated
- Vulnerability scanned
- Reviewed before introducing high-risk components
Run:
make security

before submitting security-sensitive changes.

14. Container Security
Production containers should:
- Run as non-root
- Use minimal base images
- Avoid unnecessary capabilities
- Use read-only filesystems where practical
- Pin important dependencies
- Be vulnerability scanned
- Use signed images where available

15. Infrastructure Security
Production infrastructure should use:
- Private subnets
- Security groups
- Network policies
- IAM least privilege
- Workload identities
- Private service endpoints where practical
- Centralized audit logging
- Encryption
- Secrets management
Kubernetes workloads should not receive broad cloud permissions.

16. Regional Isolation
Regional cells provide both reliability and security boundaries.

A compromised service in one region should not automatically provide unrestricted access to all global resources.

Cross-region communication should use:
- Explicit authorization
- Strong authentication
- TLS
- Narrowly scoped credentials
- Auditing
- Rate limits

17. Vulnerability Reporting
Do not publicly disclose a suspected vulnerability before coordinated remediation.

When reporting a vulnerability, provide:
- Affected component
- Vulnerability description
- Reproduction steps
- Security impact
- Affected versions
- Suggested mitigation if known
Avoid including real credentials, production data, private keys, or sensitive operational information.

18. Security Review Triggers
Security review is required for changes affecting:
- Authentication
- Authorization
- Device identity
- Command execution
- Command signing
- Human takeover
- Autonomous execution
- Safety overrides
- Secrets
- Network boundaries
- Database access
- External integrations
- Cloud IAM
- Kubernetes permissions

19. Safety and Security Relationship
Security controls must not weaken deterministic safety.

The system must prefer:
Fail Closed

for authorization and command-integrity failures.

For flight continuity, the safety architecture must define an explicit safe degraded mode rather than treating every control-plane failure as equivalent to an immediate flight termination.

20. Security Testing
Security testing should include:
- Dependency scanning
- Secret scanning
- Static analysis
- Container scanning
- API authorization tests
- Authentication tests
- Command replay tests
- Command tampering tests
- Device identity tests
- Privilege escalation tests
- Kafka authorization tests
- Database authorization tests
- Kubernetes security tests
- AI adversarial tests