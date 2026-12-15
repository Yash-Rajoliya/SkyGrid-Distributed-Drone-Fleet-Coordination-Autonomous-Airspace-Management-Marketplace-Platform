
# Command Signing

## 1. Overview

Command Signing protects operational commands sent from platform services to drones or other execution devices.

Digital signatures provide command authenticity and integrity, allowing a receiving device to verify that a command was signed by an authorized signing identity and has not been modified.

A valid signature does not independently prove that a command is safe, current, authorized for the mission, or permitted by airspace policy.

## 2. Objectives

- Authenticate command origin.
- Detect command modification.
- Prevent unauthorized command injection.
- Support replay protection.
- Bind commands to mission and device context.
- Support key rotation and revocation.
- Preserve command auditability.

## 3. Command Security Pipeline

A command must pass the platform's operational controls before signing:

1. Authenticated request origin.
2. Mission ownership and fencing validation.
3. Resource and device authorization.
4. Operating-mode policy validation.
5. Deterministic safety validation.
6. Required human approval.
7. Command construction.
8. Command signing.
9. Secure delivery.
10. Device-side verification.
11. Execution acknowledgement and reconciliation.

## 4. Signed Command Envelope

Illustrative structure:

```json
{
  "commandId": "cmd-123",
  "missionId": "mission-456",
  "droneId": "drone-789",
  "regionId": "region-1",
  "sequenceNumber": 42,
  "issuedAt": "2026-12-15T10:00:00Z",
  "expiresAt": "2026-12-15T10:00:30Z",
  "missionFence": 17,
  "commandType": "APPROVED_ACTION",
  "payloadHash": "sha256:example",
  "signingKeyId": "key-2026-01",
  "signature": "base64-signature"
}
```

The actual schema must define canonical serialization, field validation, supported algorithms, and signature encoding.

## 5. Cryptographic Requirements

Use approved digital-signature algorithms and secure cryptographic libraries.

The signing process must use a canonical representation of the command envelope.

The signature must cover all security-relevant fields, including:

- Command identifier.
- Mission identifier.
- Target device.
- Sequence number.
- Issue and expiry times.
- Mission fencing value.
- Command type.
- Payload integrity reference.
- Relevant policy or authorization context.

Algorithm selection and cryptographic parameters must be maintained through approved cryptographic policy.

## 6. Device-Side Verification

The receiving device should verify:

- Signature validity.
- Trusted signer identity.
- Key validity and revocation status.
- Target device identity.
- Mission association.
- Command expiry.
- Sequence number.
- Replay status.
- Applicable command constraints.

Commands that fail verification must not be executed.

## 7. Replay Protection

Use a combination of:

- Unique command IDs.
- Monotonic sequence numbers where supported.
- Expiry timestamps.
- Mission ownership fencing.
- Device-side replay state.
- Duplicate command detection.

A previously accepted command must not be accepted again as a new operation.

## 8. Key Management

Signing keys must be protected by an approved key-management system, preferably using hardware-backed protection where supported.

Controls include:

- Restricted signing permissions.
- Key versioning.
- Rotation.
- Revocation.
- Usage auditing.
- Separation of duties.
- Compromise response.

See `key-management.md`.

## 9. Failure Handling

If signature verification fails, reject the command and record the security event.

If key status cannot be established, do not treat the command as trusted.

If a command acknowledgement is missing, preserve an uncertain outcome and reconcile using trusted device state and telemetry. Do not blindly resend a physical command.

## 10. Audit

Record:

- Command ID.
- Mission and device references.
- Signing identity.
- Signing key version.
- Signature verification result.
- Sequence and expiry information.
- Authorization decision reference.
- Delivery and acknowledgement status.

Avoid recording sensitive command payloads unnecessarily.

## 11. Testing

- Valid signature verification.
- Payload tampering.
- Wrong-device targeting.
- Expired command rejection.
- Replay attempts.
- Sequence violations.
- Revoked-key rejection.
- Key rotation.
- Signing-service outage.
- Duplicate delivery and reconciliation.

## 12. Design Principles

- Only authorized commands are signed.
- Signatures protect integrity and origin, not safety.
- Commands are bound to mission and device context.
- Replay protection is mandatory.
- Key lifecycle is controlled.
- Uncertain physical execution outcomes require reconciliation.
