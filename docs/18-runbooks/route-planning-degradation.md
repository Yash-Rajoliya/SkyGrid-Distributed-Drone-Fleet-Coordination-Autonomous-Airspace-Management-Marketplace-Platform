
# Runbook: Route Planning Degradation

## Symptoms

- Route requests time out or fail
- Planning latency or queue depth rises
- Candidate routes fail validation
- Airspace, weather, or conflict inputs are stale

## Triage

1. Identify the planning mode, affected region, model/rule version, and request cohort.
2. Check planner latency, queue saturation, dependencies, and recent deployments.
3. Validate airspace version, weather freshness, geospatial index health, and policy configuration.
4. Determine whether the failure affects new planning, local replanning, or an already executing mission.

## Containment

- Shed noncritical planning requests according to approved priority policy.
- Disable a faulty planner version using the approved release mechanism.
- Do not return an unvalidated route as a fallback.
- Preserve active mission plans; do not overwrite them with incomplete candidates.
- If current route validity is uncertain, follow the mission-specific safety and escalation procedure.

## Recovery

1. Restore dependencies or roll back the verified faulty change.
2. Validate candidate routes against current constraints.
3. Confirm conflict and safety checks execute independently of AI optimization.
4. Run representative planning tests.
5. Re-enable a limited request cohort.
6. Monitor latency, rejection rates, and route validity.

## AI Boundary

AI-generated routes are proposals. They must pass deterministic policy, airspace, conflict, and safety validation before use.

## Closure

Confirm healthy planning, current input versions, successful validation, and explicit handling of any affected active missions.
