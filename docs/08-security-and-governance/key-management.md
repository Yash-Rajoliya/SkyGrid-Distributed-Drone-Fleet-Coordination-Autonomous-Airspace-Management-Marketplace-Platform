
# Key Management

## 1. Overview

Key Management defines the lifecycle, protection, access, rotation, revocation, and recovery of cryptographic keys used by the platform.

Cryptographic keys protect stored data, communication channels, digital signatures, device identities, and command integrity.

## 2. Objectives

- Protect keys against unauthorized disclosure.
- Restrict key usage to approved workloads.
- Separate cryptographic responsibilities.
- Support rotation and revocation.
- Preserve key availability for recovery.
- Maintain key usage audit records.
- Reduce the impact of key compromise.

## 3. Key Categories

| Key Type | Purpose |
|---|---|
| Data Encryption Key | Encrypts application or stored data. |
| Key Encryption Key | Protects other encryption keys. |
| Command Signing Key | Signs authorized operational commands. |
| Device Identity Key | Supports device authentication. |
| TLS Private Key | Establishes authenticated encrypted communication. |
| Webhook Signing Secret | Authenticates webhook payloads. |
| Token Signing Key | Signs identity or application tokens. |

Keys must not be reused across unrelated purposes.

## 4. Key Hierarchy

Where envelope encryption is used:

1. Generate a data encryption key.
2. Encrypt the data using the data encryption key.
3. Protect the data encryption key using a key encryption key.
4. Store encrypted data and wrapped key material.
5. Retrieve and unwrap the key only through authorized operations.

## 5. Key Generation

Keys must be generated using approved cryptographic random-number generators and managed cryptographic services.

Production keys must not be generated from predictable seeds or stored in source code.

## 6. Key Storage

Preferred storage includes:

- Cloud Key Management Service.
- Hardware Security Modules where required.
- Approved secrets and certificate-management infrastructure.

Private keys should remain non-exportable where practical.

## 7. Access Control

Key permissions should be restricted by:

- Workload identity.
- Key purpose.
- Environment.
- Region.
- Tenant where applicable.
- Permitted cryptographic operation.

A service that can encrypt data should not automatically receive permission to export or administer the underlying key.

## 8. Key Rotation

Rotation policy must define:

- Rotation interval or triggering event.
- Key version creation.
- Consumer migration.
- Existing-data decryption strategy.
- Old-key retention.
- Retirement conditions.
- Audit requirements.

Rotation intervals are policy-specific and must not be invented as universal constants.

## 9. Revocation and Compromise

When compromise is suspected:

1. Assess the affected key and dependent systems.
2. Restrict or revoke the key as appropriate.
3. Stop new use of compromised key material.
4. Issue replacement keys.
5. Rotate dependent credentials or certificates.
6. Revalidate affected data and signatures.
7. Investigate potentially unauthorized operations.
8. Preserve audit evidence.
9. Document recovery and residual risk.

For command-signing keys, evaluate outstanding commands and device trust state.

## 10. Key Recovery

Recovery procedures must protect against unauthorized restoration.

Key recovery should require approved authorization and be tested as part of disaster-recovery exercises.

Loss of required decryption keys may make data permanently inaccessible; recovery dependencies must be documented.

## 11. Separation of Duties

Where appropriate, separate:

- Key administration.
- Key usage.
- Security approval.
- Recovery authorization.
- Audit review.

No single workload should receive unrestricted access to all key-management operations.

## 12. Audit

Record:

- Key creation.
- Key version changes.
- Key usage.
- Permission changes.
- Rotation.
- Revocation.
- Recovery operations.
- Failed key-access attempts.

## 13. Testing

- Key generation tests.
- Access-policy tests.
- Rotation tests.
- Revocation tests.
- Recovery tests.
- Non-exportability verification.
- Compromise-response exercises.
- Signing-key validation.

## 14. Design Principles

- Keys are purpose-specific.
- Key access is least-privilege.
- Key lifecycle is controlled and auditable.
- Rotation and recovery are tested.
- Compromised keys are promptly restricted.
