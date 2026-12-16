
# Runbook: Stale Airspace Data

## Symptoms

- Airspace feed ingestion stops or falls behind.
- Restriction versions are outdated.
- Route validation disagrees with a newer source.
- A data source reports inconsistent effective times or provenance.

## Triage

1. Identify affected region, source, feed version, effective interval, and last successful update.
2. Check source connectivity, signature or authenticity validation, parsing, and publication.
3. Compare authoritative source versions with local projections.
4. Determine which missions and candidate routes depend on the affected data.

## Containment

- Mark airspace inputs stale or indeterminate.
- Do not treat a missing restriction as permission to fly.
- Block new affected operations when policy requires current authoritative data.
- Reassess active missions using the approved safety procedure.
- Preserve source payloads and version metadata for investigation.

## Recovery

1. Restore and validate the approved source feed.
2. Verify provenance, effective time, geometry, altitude datum, and jurisdiction.
3. Apply version-aware updates and rebuild affected spatial projections.
4. Revalidate candidate routes and active mission plans.
5. Confirm conflict detection uses the updated version.
6. Resume only after the required safety and operational approvals.

## Do Not

- Merge conflicting restrictions using last-write-wins without domain approval.
- Treat marketplace reservations as airspace authorization.
- Allow AI to override deterministic restriction checks.

## Closure

Confirm fresh validated data, updated projections, affected-mission reassessment, and documented residual uncertainty.
