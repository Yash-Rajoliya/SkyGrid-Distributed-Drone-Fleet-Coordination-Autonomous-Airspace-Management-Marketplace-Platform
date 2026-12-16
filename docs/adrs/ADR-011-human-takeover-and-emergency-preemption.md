
# ADR-011: Human Takeover and Emergency Preemption

- **Status:** Accepted
- **Decision type:** Operational authority and emergency control

## Context

The platform supports human-controlled, assisted, semi-autonomous, supervised-autonomy, and fully autonomous operating modes. Authorized people may need to take control, pause a mission, or request emergency preemption when conditions change.

A takeover request can race with in-flight commands, connectivity loss, stale telemetry, or an uncertain physical execution outcome. A UI acknowledgment alone cannot prove that the drone has accepted or completed the transition.

## Decision

Implement human takeover and emergency preemption as explicit, authenticated, versioned, auditable workflows.

The workflow must:

- Authenticate the requester and validate role, organization, mission, and operational scope.
- Apply the configured priority and safety policy for takeover and emergency actions.
- Check current mode, mission ownership, pending commands, and available telemetry.
- Issue only authorized transition commands through the normal trusted command path, with any approved emergency-specific priority rules.
- Preserve command sequence, expiry, fencing, and audit semantics.
- Reconcile receipts and telemetry to determine whether the transition occurred.
- Report confirmed, rejected, failed, or indeterminate outcomes accurately.

Emergency preemption may supersede lower-priority work only as permitted by approved safety policy. It does not grant arbitrary command authority or justify bypassing onboard safety mechanisms.

## Alternatives Considered

1. **Treat a UI request as completed takeover:** Rejected because requests can be delayed, rejected, or lost.
2. **Let emergency actions bypass all validation:** Rejected because unrestricted bypass can create additional hazards.
3. **Use the same priority as ordinary mission commands:** May not meet approved emergency response needs; emergency precedence must be explicitly defined and tested.

## Consequences

### Positive

- Clarifies who can intervene and how intervention is verified.
- Makes races and uncertain outcomes explicit.
- Preserves audit evidence for safety and incident investigation.

### Negative and Risks

- Takeover may not complete when communication is unavailable.
- Conflicting operator requests require defined arbitration.
- Emergency behavior depends on approved onboard and jurisdictional procedures.
- Incorrect authority configuration can prevent valid intervention or permit unauthorized control.

## Required Controls

- Strong identity and scoped authorization.
- Explicit mode-transition state machine.
- Defined behavior for pending or ambiguous commands.
- Independent audit of requests, decisions, issued commands, and evidence.
- Clear UI distinction between requested, accepted, confirmed, and indeterminate states.
- Regular simulation and failure testing.

## Validation Criteria

- Unauthorized takeover is denied and audited.
- Race conditions with in-flight commands are tested.
- Connectivity loss does not produce a false success indication.
- Emergency priority behavior matches approved safety policy.
- Operator runbooks explain escalation and uncertainty handling.

## Review Triggers

Reassess when operating modes, command channels, onboard control capabilities, or jurisdictional requirements change.

## Related Decisions

- ADR-010: AI Is Advisory; Safety Is Authoritative
- ADR-008: Regional-Cell Architecture
