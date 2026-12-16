
# Runbook: Safety Engine Unavailable

## Critical Rule

Do not bypass, replace with an unapproved fallback, or disable mandatory safety validation to restore throughput.

## Triage

1. Confirm whether the safety engine is unavailable, unhealthy, overloaded, or returning indeterminate results.
2. Identify affected command paths, regions, versions, and dependencies.
3. Check policy/configuration loading, airspace data, model dependencies, and deployment changes.
4. Determine whether already-issued commands may be in flight.

## Containment

- Block new commands that require unavailable mandatory validation.
- Keep independent emergency controls and approved device-side safeguards operational.
- Preserve mission and command state.
- Do not interpret timeout or indeterminate results as approval.
- Avoid uncontrolled retries that amplify the outage.

## Recovery

1. Restore the approved safety-engine version and required policy data.
2. Verify integrity and provenance of configuration.
3. Run deterministic test vectors and safety regression tests.
4. Confirm denial, timeout, and indeterminate behavior fail safely.
5. Validate the complete command pipeline in a controlled environment.
6. Obtain the required safety-owner approval.
7. Resume a limited cohort and monitor decisions.

## Active Missions

Assess affected missions using the approved operational procedure. Do not invent universal maneuvers or command sequences; use jurisdiction-specific and organization-approved emergency guidance.

## Closure

Document outage duration, blocked operations, safety validation evidence, in-flight command disposition, approvals, and corrective actions.
