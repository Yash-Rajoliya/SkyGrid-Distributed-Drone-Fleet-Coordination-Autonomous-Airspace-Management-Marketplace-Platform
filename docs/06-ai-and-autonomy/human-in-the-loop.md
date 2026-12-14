
# Human in the Loop

## 1. Overview

Human in the Loop defines how operators and authorized personnel participate in AI-assisted and autonomous platform workflows.

It provides approval, review, intervention, takeover, escalation, and emergency-preemption capabilities.

Human involvement is determined by operating mode, mission risk, policy requirements, and operational conditions.

## 2. Objectives

- Enable human approval of sensitive decisions.
- Support operator review of AI recommendations.
- Provide mission pause and cancellation workflows.
- Support control takeover.
- Enable emergency preemption.
- Preserve accountability and audit history.
- Prevent AI workflows from obstructing human authority.

## 3. Human Interaction Types

| Interaction | Description |
|---|---|
| Recommendation Review | Operator reviews an AI-generated recommendation. |
| Approval | Authorized person approves a scoped action. |
| Rejection | Operator rejects a proposed action. |
| Modification | Operator requests a revised proposal. |
| Mission Pause | Authorized intervention pauses mission progression. |
| Mission Cancellation | Mission is cancelled through its authoritative workflow. |
| Control Takeover | Human assumes the applicable control authority. |
| Emergency Preemption | Emergency workflow takes precedence over normal operation. |

## 4. Approval Workflow

1. AI or autonomy service generates a proposal.
2. Policy engine determines whether human approval is required.
3. Approval service creates a review request.
4. Operator receives relevant mission context.
5. Operator reviews evidence, risks, and uncertainty.
6. Operator approves, rejects, or requests changes.
7. Approval service records the outcome.
8. Owning domain service revalidates current state.
9. Authorized workflow continues.

An approval must be scoped to the specific action, mission, version, and validity conditions.

## 5. Approval Record

An approval record should include:

- Approval ID.
- Request ID.
- Mission ID.
- Proposed action.
- Requesting service or agent.
- Reviewing user identity.
- Decision.
- Decision timestamp.
- Applicable policy version.
- Route or resource version.
- Supporting evidence references.
- Validity conditions.
- Reason or comments.

## 6. Approval Expiration

Approval may become invalid when:

- Its validity interval expires.
- The mission materially changes.
- The proposed action changes.
- Relevant safety conditions change.
- The drone assignment changes.
- The route version changes.
- The applicable policy changes.

The owning service must re-evaluate the request before execution.

## 7. Human Takeover

Human takeover is an authoritative operational transition.

The platform must:

1. Authenticate the authorized operator.
2. Verify takeover permissions.
3. Coordinate with the relevant mission and control services.
4. Prevent conflicting autonomous actions.
5. Establish the applicable control state.
6. Record the takeover event.
7. Verify the resulting operational state.

A takeover request is not equivalent to confirmed control transfer.

## 8. Emergency Preemption

Emergency preemption must have precedence over normal autonomous workflow progression.

It must not depend on:

- AI inference.
- Agent orchestration.
- Model availability.
- Optimization completion.
- Recommendation approval.

The emergency workflow is controlled by authoritative operational services and applicable safety policy.

## 9. User Interface Requirements

Operator interfaces should show:

- Mission identity and status.
- Current operating mode.
- Proposed action.
- Supporting evidence.
- Confidence and uncertainty.
- Applicable restrictions.
- Approval deadline.
- Available intervention actions.
- Current control authority.
- Confirmation of completed state transitions.

The interface must distinguish requested actions from confirmed outcomes.

## 10. Failure Handling

If the approval service is unavailable:

- Do not assume approval.
- Preserve the pending request.
- Apply the configured hold or escalation policy.

If takeover confirmation is unavailable:

- Display the state as pending or indeterminate.
- Do not claim that control has transferred.
- Follow the approved emergency procedure.

## 11. Observability

Track:

- Approval request volume.
- Approval latency.
- Approval and rejection rates.
- Expired requests.
- Takeover request and completion outcomes.
- Emergency preemption events.
- Operator intervention frequency.

## 12. Testing

- Approval lifecycle tests.
- Expired approval tests.
- Changed-context revalidation tests.
- Unauthorized approval tests.
- Concurrent approval tests.
- Human takeover tests.
- Emergency preemption tests.
- Operator disconnect tests.
- UI state-consistency tests.

## 13. Design Principles

- Human authority is explicit.
- Approval is scoped and time-bound.
- Requested actions differ from confirmed outcomes.
- Takeover cannot be blocked by AI.
- Emergency preemption is independent of AI availability.
- Every intervention is auditable.
