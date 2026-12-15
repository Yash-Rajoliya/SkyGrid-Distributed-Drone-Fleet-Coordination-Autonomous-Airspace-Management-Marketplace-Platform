# Fault Injection

## 1. Purpose

Fault injection tests whether the system handles specific failures according to its reliability and safety contracts.

## 2. Candidate experiments

- Add latency and errors to a noncritical dependency.
- Terminate a worker during event processing.
- Interrupt a consumer between side effect and offset commit.
- Delay or duplicate events.
- Exhaust a bounded worker pool.
- Make Redis unavailable and verify authoritative fallback behavior.
- Partition a service from its database.
- Expire a lease while a stale process continues running.
- Drop a command acknowledgment while telemetry remains available.
- Make telemetry stale or unavailable.
- Disable model serving and verify the approved fallback.
- Interrupt a region-to-region network path.

## 3. Experiment definition

Every experiment should specify:
- Hypothesis and affected services.
- Environment and approved scope.
- Expected degradation and recovery behavior.
- Safety and data-integrity invariants.
- Monitoring and evidence collection.
- Abort conditions and responsible operator.
- Cleanup and restoration procedure.
- Result, deviations, and corrective actions.

## 4. Safety restrictions

Begin in local development, simulation, or isolated staging environments. Experiments involving real aircraft, active missions, airspace, or command delivery require explicit operational authorization, suitable test controls, and an approved safety plan.

Do not introduce faults into a live physical operation solely to test a recovery assumption.

## 5. Validation

A passing experiment demonstrates that the expected behavior occurred under the tested conditions. It does not prove resilience against every fault combination.

## 6. Acceptance criteria

- Experiments are reproducible and bounded.
- Safety invariants are checked throughout.
- Abort conditions are actionable.
- Findings produce tracked remediation work.
