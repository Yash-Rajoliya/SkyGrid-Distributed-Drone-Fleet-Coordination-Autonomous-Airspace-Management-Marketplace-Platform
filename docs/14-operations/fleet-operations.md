# Fleet Operations

## 1. Purpose

Define the operational process for monitoring fleet readiness, connectivity, maintenance, capacity and exceptions.

## 2. Fleet State

Distinguish registered, verified, ready, active, degraded, suspended, maintenance, quarantined and decommissioned states according to the authoritative lifecycle model. Platform status does not prove that a drone is airborne or operationally safe.

## 3. Readiness Checks

Evaluate identity, authorization, capability, battery, connectivity, telemetry freshness, maintenance status, pilot or supervisory requirements and applicable policy.

## 4. Connectivity Loss

Mark the relevant telemetry and control state as stale or unknown according to policy. Follow the approved response for the affected operating mode and mission. Do not infer a physical location from the last observation without marking its age and uncertainty.

## 5. Maintenance and Quarantine

Record the reason, authority, effective time and release conditions. Revalidate the drone before returning it to eligible capacity.

## 6. Fleet Capacity

Capacity is a versioned estimate. Final mission assignment must revalidate availability, resource ownership and current eligibility before committing.

## 7. Autonomy Modes

Human-controlled, assisted, semi-autonomous, supervised autonomy and fully autonomous operation have distinct supervision and takeover requirements. Operators must know the active mode and the applicable escalation path.

## 8. Incident Handling

For fleet-wide degradation, identify affected devices and common dependencies. Avoid issuing bulk commands without validated scope, authorization and safety checks.

## 9. Audit

Record operational interventions, mode changes, quarantine decisions, maintenance release and capacity changes with actor and reason.