# Pilot Authorization

## 1. Purpose

Pilot Authorization determines whether an authenticated pilot may perform a specific duty for a particular mission, drone, organization, region, and operating mode.

## 2. Authorization Inputs

- Authenticated pilot identity.
- Organization and mission relationship.
- Requested role and operation.
- Credential status, scope, endorsements, and expiry.
- Active restrictions and suspension status.
- Assignment state and time window.
- Drone class and required control capabilities.
- Regional policy and applicable operating rules.
- Current mission and safety state.

## 3. Decision Model

Return an explicit decision such as `ALLOW`, `DENY`, or `INDETERMINATE`, with reason codes, policy version, evidence references, and evaluation time. `INDETERMINATE` must not be interpreted as permission.

## 4. Authorization vs Authentication

Authentication establishes the caller's identity under the relevant protocol. Authorization evaluates whether that identity may perform the requested action. Neither alone proves that a physical action is safe or that a drone is currently reachable.

## 5. Control Sessions

For control or takeover sessions, verify the assigned role, session validity, device/channel authentication, mission binding, and current command authority. Control transfer requires a clear handoff state and acknowledgement; two controllers must not independently issue conflicting commands.

## 6. Revocation and Emergency Handling

Revoked credentials, expired assignments, or newly imposed restrictions must invalidate affected permissions according to policy. Emergency preemption uses a dedicated, auditable safety procedure and must not rely on an ordinary pilot permission override.

## 7. Audit

Record subject, action, resource, decision, reason, policy version, time, and correlation ID. Avoid placing credential secrets or unnecessary personal data in audit events.

## 8. Acceptance Criteria

- Unknown authorization state fails closed for protected actions.
- Authorization is scoped to the requested duty and resource.
- Control sessions enforce exclusive or explicitly coordinated authority.
- Every protected command still passes the command and safety boundary.

## 9. Related Documents

- `pilot-management.md`
- `pilot-certification.md`
- `pilot-assignment.md`
- `../../04-distributed-systems/command-sequencing.md`