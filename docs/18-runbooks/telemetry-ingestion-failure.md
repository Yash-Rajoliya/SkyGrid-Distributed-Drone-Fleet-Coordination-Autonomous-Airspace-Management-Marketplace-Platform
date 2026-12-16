
# Runbook: Telemetry Ingestion Failure

## Symptoms

- Missing, delayed, or out-of-order drone telemetry
- Ingestion errors, dropped messages, or rising Kafka lag
- Fleet state appears frozen or contradictory
- Device connectivity reports diverge from observed data

## Triage

1. Identify affected region, gateway, device cohort, protocol, and time window.
2. Check device connectivity, gateway health, authentication, broker availability, and schema validation.
3. Inspect sequence numbers, timestamps, event provenance, and ingestion lag.
4. Distinguish an ingestion outage from actual device disconnection.
5. Determine whether missions depend on affected telemetry for safety or completion verification.

## Containment

- Mark affected telemetry as stale or unknown according to the domain contract.
- Prevent stale data from qualifying a drone for new missions.
- Preserve raw messages and rejection evidence where policy permits.
- Apply bounded buffering and backpressure.
- Do not fabricate missing positions or infer safe physical states.

## Recovery

1. Restore gateway and downstream dependencies.
2. Validate device authentication and message schemas.
3. Resume ingestion with deduplication and sequence checks.
4. Reprocess only approved telemetry records using idempotent handlers.
5. Recompute projections and freshness indicators.
6. Reconcile missions whose outcomes depend on missing telemetry.

## Escalation

Escalate if loss of telemetry makes command safety, vehicle location, mission completion, or emergency status indeterminate.

## Closure

Verify fresh authenticated telemetry, acceptable ingestion lag, valid sequence handling, and explicit treatment of unresolved device state.
