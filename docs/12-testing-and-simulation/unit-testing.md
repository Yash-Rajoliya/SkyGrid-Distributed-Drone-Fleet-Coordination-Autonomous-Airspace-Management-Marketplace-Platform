# Unit Testing

## 1. Purpose

Verify individual functions, domain objects, state transitions and deterministic algorithms in isolation.

## 2. Suitable Targets

- Mission and drone lifecycle transition rules.
- Autonomy-mode policy evaluation.
- Command expiry, sequence and idempotency validation.
- Reservation overlap and resource eligibility.
- Airspace geometry validation and policy predicates.
- Battery feasibility calculations.
- Retry classification and backoff calculation.
- Ownership lease and fencing-token comparisons.
- Event schema normalization and validation.
- Optimizer result classification and confidence handling.

## 3. Test Structure

Use the arrange-act-assert pattern. Each test should state the preconditions, action and expected behavior. Keep tests independent and make failure messages specific.

## 4. Boundary and Property Tests

Test empty input, maximum supported input, invalid units, timestamp boundaries, expired authorization, duplicate identifiers, numeric extremes and malformed geometries.

Use property-based testing for invariants such as monotonic sequence checks, idempotent transformations, valid state transitions and geometry constraints. Seed randomized tests when reproducibility is required.

## 5. Time and Randomness

Inject clocks, random-number generators and identifiers where appropriate. Avoid tests that depend on wall-clock timing or uncontrolled randomness.

## 6. Safety Invariants

Examples include:

- An indeterminate mandatory safety result is not approval.
- A stale fencing token cannot update owned state.
- A rejected transition does not mutate authoritative state.
- An expired command cannot become valid because it is retried.
- AI output cannot directly authorize a command.
- A mode transition cannot bypass required takeover or authorization checks.

## 7. Mocks and Fakes

Use mocks for interaction assertions and fakes for controlled behavior. Do not rely exclusively on mocks for complex database isolation, spatial operators or broker delivery semantics; cover those with integration tests.

## 8. Quality Gate

Unit tests must be repeatable, fast enough for routine CI and free of hidden dependencies on external services. Coverage is a diagnostic measure, not the sole acceptance criterion.