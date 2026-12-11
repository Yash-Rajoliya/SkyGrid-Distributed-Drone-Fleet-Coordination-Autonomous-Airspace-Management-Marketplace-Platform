# Human Takeover

## 1. Purpose

Provide an authorized human with a controlled way to assume operational control from an automated or autonomous workflow when the operating policy permits or requires intervention.

## 2. Takeover Triggers

- Explicit operator request.
- Safety or policy escalation.
- Unexpected mission behavior.
- Loss of required autonomy prerequisites.
- Approved emergency intervention.
- Supervisory decision under the operating contract.

## 3. Authorization

Verify the operator's identity, role, organization scope, mission assignment, control eligibility, and any required certification. An authenticated user is not automatically authorized to control every drone or mission.

## 4. Takeover Workflow

1. Receive and persist the takeover request.
2. Validate authorization and mission scope.
3. Notify the current controller or autonomy component when feasible.
4. Establish the approved handoff protocol.
5. Resolve pending commands and ambiguous physical outcomes as required.
6. Update control-session and mode state using the authoritative mission owner.
7. Apply a new control epoch or equivalent fencing mechanism where required.
8. Confirm takeover to the operator.
9. Continue through the normal command and safety enforcement path.

## 5. Priority and Emergency Handling

A safety-critical takeover may require a predefined expedited protocol. The protocol must specify what can be preempted, how stale commands are handled, and how authority is established.

Do not rely solely on a UI indication to establish that takeover has succeeded.

## 6. Communication Failure

If takeover cannot be confirmed, show the control state as pending or uncertain and execute the configured fallback. Do not imply that the human has control when the trusted control boundary has not acknowledged the handoff.

## 7. Audit and Observability

Record request time, operator identity, previous controller, resulting controller, transition epoch, pending commands, and takeover result.

## 8. Acceptance Criteria

- Only authorized humans can take control.
- Conflicting old-controller actions are fenced or rejected as required.
- Takeover status reflects authoritative state.
- Uncertain physical outcomes remain available for reconciliation.