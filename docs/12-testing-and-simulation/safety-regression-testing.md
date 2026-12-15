# Safety Regression Testing

## 1. Purpose

Ensure changes to services, policies, data models, models or infrastructure do not weaken required safety properties.

## 2. Core Invariants

- Mandatory safety checks cannot be skipped.
- An indeterminate result cannot be treated as approval.
- Expired or unauthorized commands cannot be dispatched.
- Command sequence and ownership fencing are enforced.
- AI recommendations cannot bypass authorization or signing.
- Human takeover and emergency policies have defined precedence.
- Stale telemetry is not silently treated as current.
- Replanning preserves the prior plan until a candidate is accepted.
- Unknown physical outcomes are reconciled before resumption.
- Reservation and resource ownership rules remain enforced under concurrency.

## 3. Test Sources

Use unit, property-based, integration, contract, simulation and end-to-end tests. Add adversarial and mutation tests where practical to verify that removing a safety check causes a test failure.

## 4. Versioned Safety Cases

Associate important safety requirements with test IDs, policy versions, expected evidence and owners. A policy change should identify which scenarios require reapproval.

## 5. Fault Injection

Test safety dependencies becoming unavailable, returning stale versions, timing out, returning malformed data or disagreeing with another trusted source.

## 6. Evidence

Preserve inputs, expected outcomes, actual decisions, relevant state versions, command metadata and failure traces. Protect sensitive evidence and maintain access controls.

## 7. Release Gate

A failed mandatory safety regression is a release blocker. Performance gains, model-quality gains or successful happy-path tests do not waive this requirement.

## 8. Limitations

Automated regression coverage does not replace the broader safety case, hazard analysis, regulatory obligations or operational validation.