
# Runbook: Credential Compromise

## Objective

Contain suspected compromise of user, service, device, signing, or infrastructure credentials.

## Immediate Actions

1. Open a security incident and identify the incident commander.
2. Determine credential type, identity, privileges, affected regions, and exposure window.
3. Preserve authentication logs, key-use evidence, command audit trails, and relevant network telemetry.
4. Revoke or disable the compromised credential through the approved mechanism.
5. Rotate dependent credentials and keys according to the key-management procedure.
6. Restrict suspicious sessions, identities, or command sources.
7. Preserve essential safety capabilities without retaining compromised trust.

## Drone Command Implications

- Assess whether the credential could sign, authorize, or deliver physical commands.
- Identify commands issued during the exposure window.
- Verify signing-key versions and revocation enforcement.
- Reconcile command receipts and physical outcomes.
- Do not assume that revoking a credential reverses commands already accepted by a device.

## Recovery

1. Establish a trusted identity and key state.
2. Issue replacement credentials using approved enrollment.
3. Validate device, service, and operator authorization.
4. Review mission ownership and regional access.
5. Restore limited access and monitor for renewed misuse.
6. Conduct an audit of actions performed by the compromised identity.

## Escalation

Follow the organization's security, privacy, legal, and regulatory notification requirements. Do not make external notification decisions outside the authorized process.

## Closure

Confirm containment, rotation, authorization validation, command impact assessment, evidence preservation, and assigned remediation work.
