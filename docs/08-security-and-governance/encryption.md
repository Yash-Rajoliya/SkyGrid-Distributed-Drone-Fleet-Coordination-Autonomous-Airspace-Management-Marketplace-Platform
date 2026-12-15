
# Encryption

## 1. Overview

Encryption protects platform information against unauthorized disclosure while data is transmitted, stored, backed up, or exchanged with external systems.

The platform applies encryption controls according to data classification, threat exposure, deployment environment, and approved cryptographic policy.

## 2. Objectives

- Protect data confidentiality.
- Preserve communication integrity.
- Reduce exposure from storage compromise.
- Secure inter-service communication.
- Protect backups and archives.
- Support controlled key rotation.
- Meet applicable contractual and regulatory obligations.

## 3. Encryption in Transit

All external API communication must use TLS.

Internal service communication must use authenticated and encrypted channels according to the service trust model.

Controls include:

- Approved TLS versions and cipher suites.
- Certificate validation.
- Certificate lifecycle management.
- Mutual TLS where required.
- Secure webhook delivery.
- Encrypted database connections.
- Encrypted message-broker connections.

Insecure protocol versions and certificate-validation bypasses are prohibited.

## 4. Encryption at Rest

Encryption at rest applies to:

- PostgreSQL and PostGIS storage.
- Redis persistence where enabled.
- Kafka storage and retained messages.
- S3 objects and backups.
- OpenSearch indexes and snapshots.
- Container and persistent volumes.
- Audit archives.
- Exported files and reports.

Use managed encryption services or approved cryptographic implementations.

## 5. Application-Level Encryption

Additional application-level encryption may be required for particularly sensitive fields.

Examples include:

- Personal information.
- Sensitive partner credentials.
- Device provisioning material.
- Highly sensitive operational records.

Application-level encryption must define key ownership, field handling, search limitations, and recovery behavior.

## 6. Cryptographic Policy

Cryptographic algorithms, key lengths, protocols, and parameters must follow approved organizational policy and current security guidance.

Do not hardcode cryptographic parameters independently in individual services.

Use maintained cryptographic libraries rather than custom cryptographic implementations.

## 7. Key Separation

Separate keys by:

- Environment.
- Region.
- Tenant where required.
- Data purpose.
- Encryption versus signing.
- Application or service boundary.

Command-signing keys must not be reused as general data-encryption keys.

## 8. Key Rotation

Encryption keys must support controlled rotation.

Rotation should include:

1. Create a new key version.
2. Grant approved consumers access.
3. Begin encrypting new data with the new version.
4. Re-encrypt or retain access to existing data as required.
5. Verify recovery and decryption.
6. Retire the old version according to policy.

## 9. Backup and Recovery

Backups and snapshots must remain encrypted.

Recovery procedures must verify that the required key versions remain available.

Key recovery and backup access must be separately authorized and audited.

## 10. Failure Handling

If encryption or key access fails, sensitive data operations must not silently fall back to plaintext.

Services should return controlled errors and preserve operational evidence.

## 11. Observability

Monitor:

- TLS configuration failures.
- Certificate expiry.
- Encryption operation failures.
- Key access denials.
- Rotation status.
- Unencrypted storage findings.
- Backup encryption status.

## 12. Testing

- TLS configuration tests.
- Certificate validation tests.
- Encryption-at-rest verification.
- Key rotation tests.
- Backup and restore tests.
- Access-control tests.
- Plaintext leakage tests.

## 13. Design Principles

- Encrypt data in transit and at rest.
- Apply stronger protection to sensitive information.
- Separate keys by purpose and boundary.
- Manage cryptographic parameters centrally.
- Never silently downgrade encryption.
