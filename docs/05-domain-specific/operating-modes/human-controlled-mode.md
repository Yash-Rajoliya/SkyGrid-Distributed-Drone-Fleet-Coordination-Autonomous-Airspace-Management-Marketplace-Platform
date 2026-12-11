# Human-Controlled Mode

## 1. Purpose

Human-controlled mode makes an authorized human the primary source of normal operational control inputs. The platform still enforces identity, authorization, command integrity, operational restrictions, and deterministic safety rules.

Human control does not mean unrestricted control.

## 2. Roles

Depending on the operation, roles may include the remote pilot, supervising operator, mission controller, and authorized safety personnel. The deployment's regulatory and operating model defines which roles are required.

## 3. Control Flow

1. Authenticate the human operator.
2. Verify organization, mission, drone, and control-session authorization.
3. Establish an authenticated control session.
4. Validate each input against mode policy and current operational constraints.
5. Apply deterministic safety checks.
6. Sequence, authorize, sign, and dispatch accepted commands.
7. Record command receipts and telemetry.
8. Notify the operator of rejected, delayed, or uncertain actions.

## 4. Control Session

A session should have an identity, target scope, authorization expiry, ownership reference, heartbeat or liveness policy, and auditable start/end events.

Loss of the control connection triggers the configured response; it must not silently grant unrestricted autonomy.

## 5. Safety Enforcement

The trusted command boundary rejects unauthorized targets, expired commands, stale ownership epochs, invalid sequences, and actions that violate applicable safety rules.

Emergency actions follow the approved emergency policy.

## 6. Handover

Switching to another pilot or operating mode requires explicit authorization, ownership/session transition, and confirmation that the new controller is eligible and ready.

## 7. Observability

Record controller identity, session health, command latency, rejected inputs, communication loss, takeover requests, and unresolved command outcomes.

## 8. Acceptance Criteria

- Only authorized operators can control assigned resources.
- Loss of connection follows a defined policy.
- Human inputs cannot bypass safety validation.
- Every accepted control action is traceable.
- Mode changes are explicit and auditable.