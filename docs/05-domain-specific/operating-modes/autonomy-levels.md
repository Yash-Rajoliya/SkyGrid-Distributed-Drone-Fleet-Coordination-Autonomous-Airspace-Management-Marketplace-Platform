# Autonomy Levels

## 1. Purpose

Define a platform-specific vocabulary for the degree of automation and human involvement in a mission.

These levels are an internal operating model, not a claim that the labels correspond directly to a particular regulatory classification.

## 2. Dimensions

Evaluate autonomy using separate dimensions:
- Who proposes actions.
- Who approves actions.
- Who executes permitted actions.
- Whether human supervision is required.
- Whether continuous intervention is expected.
- Which decisions are automated.
- Which fallback actions are permitted.

A single numeric score is insufficient to express all of these dimensions safely.

## 3. Operating Modes

### Human-controlled

A human supplies normal control inputs. The platform validates and enforces applicable constraints.

### Assisted

The system provides information and recommendations. The human retains the defined operational decision authority.

### Semi-autonomous

The system performs a bounded set of approved actions and requests human involvement at defined decision boundaries.

### Supervised autonomy

The system performs a broader preapproved set of actions under an explicit supervision and intervention contract.

### Fully autonomous

The system executes an eligible mission without continuous human input for in-scope decisions, subject to the approved operating envelope and safety controls.

## 4. Independent Safety Controls

Operating mode does not change the need for authentication, authorization, ownership fencing, command integrity, expiry, sequencing, and applicable deterministic safety checks.

## 5. Configuration

Each mode has a versioned policy defining eligibility, permissions, limits, monitoring, transition requirements, and failure responses.

## 6. Mode Transitions

A transition is a controlled state change, not merely a UI toggle. Validate the source mode, requested target mode, current mission state, operator permissions, required approvals, and target-mode prerequisites.

## 7. Avoiding Ambiguity

Interfaces and logs should identify the active mode and policy version. Avoid using “autonomous” as an unexplained boolean when the actual permission set matters.

## 8. Acceptance Criteria

- Every mode has explicit and testable permissions.
- Mode labels map to versioned policies.
- Transitions are authorized and audited.
- No mode bypasses the common safety enforcement boundary.