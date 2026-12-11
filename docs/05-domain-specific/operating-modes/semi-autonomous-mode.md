# Semi-Autonomous Mode

## 1. Purpose

Semi-autonomous mode permits the system to execute an explicitly approved subset of mission actions while a human remains available for defined approvals, supervision, intervention, or exceptions.

The precise division of responsibility is mission- and policy-specific.

## 2. Authority Model

The operating-mode policy specifies:
- Actions the system may initiate autonomously.
- Actions requiring human approval.
- Conditions that require a pause or takeover.
- Supervision and communication requirements.
- Allowed mission and environmental boundaries.
- Escalation deadlines and failure behavior.

## 3. Execution Workflow

1. Validate mission and mode eligibility.
2. Obtain required human approvals.
3. Establish a valid mission owner and execution session.
4. Execute only actions allowed by the approved policy.
5. Monitor telemetry, constraints, and system health.
6. Request approval when a decision crosses the configured authority boundary.
7. Pause, replan, or enter the approved fallback when required.
8. Record decisions and outcomes.

## 4. Boundaries

Autonomous actions must remain within the approved plan, operational envelope, command scope, and current safety constraints.

A recommendation or plan extension outside those boundaries requires the required authorization and validation.

## 5. Human Availability

If human intervention is required but unavailable, the system follows a predefined safe response. It must not silently promote itself to a more autonomous mode.

## 6. Mode Changes

Transition to or from semi-autonomous mode requires a versioned transition record and validation of the target mode's prerequisites.

## 7. Audit and Observability

Track autonomous action counts, approval requests, approval latency, intervention events, boundary violations, and time spent in restricted states.

## 8. Acceptance Criteria

- Autonomous actions are limited to explicit policy grants.
- Required approvals are enforced at the execution boundary.
- Loss of supervision follows a defined response.
- Mode escalation cannot occur implicitly.