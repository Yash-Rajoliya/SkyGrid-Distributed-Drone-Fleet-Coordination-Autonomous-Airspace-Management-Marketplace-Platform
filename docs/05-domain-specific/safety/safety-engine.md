# Safety Engine

## 1. Purpose

The Safety Engine evaluates operational proposals against versioned mandatory rules and returns an auditable decision. It is a policy-enforcement component, not a route optimizer or autonomous flight controller.

## 2. Evaluation Types

The engine supports the following logical evaluation types:

- Mission activation.
- Route and route-revision validation.
- Flight-state transition.
- Command authorization precondition.
- In-flight reassessment.
- Emergency response selection.
- Resource or operating-mode transition.

Each evaluation type has a defined rule set and required inputs.

## 3. Inputs

Inputs may include mission and route versions, drone capabilities, current state and uncertainty, airspace versions, geofence geometry, weather, battery state, traffic predictions, operating mode, jurisdiction, and command metadata.

Each safety-critical input must include applicable provenance, timestamp, units, coordinate reference, and validity information.

## 4. Evaluation Pipeline

1. Authenticate the caller and validate the request schema.
2. Resolve the subject and its authoritative regional owner.
3. Validate required input freshness and completeness.
4. Resolve the applicable policy and rule-set version.
5. Evaluate hard constraints.
6. Evaluate interactions with traffic and shared resources.
7. Apply approval and emergency-state requirements.
8. Produce a structured decision with reason codes.
9. Persist or reliably publish the decision evidence.
10. Return the decision and its validity conditions.

## 5. Decision Semantics

- `ALLOW`: all required rules passed for the evaluated context.
- `DENY`: one or more mandatory rules failed.
- `REQUIRES_APPROVAL`: a permitted workflow requires an authorized human or policy-defined approver.
- `INDETERMINATE`: the engine cannot establish a reliable result.

An `ALLOW` decision is scoped to its subject, versions, inputs, and validity. It does not grant unrestricted permission for later commands.

## 6. Determinism and Reproducibility

For a fixed policy version and identical normalized inputs, the mandatory evaluation should produce the same decision and reason codes. Nondeterministic upstream predictions must be recorded as inputs with their versions and uncertainty.

Safety decisions must not depend on undocumented model behavior or mutable external state that cannot be identified later.

## 7. Performance and Resilience

Use bounded execution time, explicit dependency deadlines, input-size limits, and controlled concurrency. Cache only when the cache key includes every relevant version and the decision's validity permits reuse.

When a critical dependency fails, return a defined failure result. Do not return a default `ALLOW`.

## 8. Versioning

Policy changes require review, versioning, test evidence, and controlled rollout. Every decision identifies the policy version used. A new policy does not retroactively rewrite historical decisions.

## 9. Security

Authenticate service callers, authorize evaluation types, validate data contracts, protect policy changes, and restrict access to sensitive telemetry. Treat planner and AI outputs as untrusted proposals.

## 10. Acceptance Criteria

- Decisions are structured and auditable.
- Missing or stale required inputs cannot silently pass.
- Policy versions are explicit.
- Timeouts and retries are bounded.
- Duplicate requests can be correlated or deduplicated.
- Final command enforcement independently validates command-specific requirements.
- Safety regression tests run before policy or engine releases.