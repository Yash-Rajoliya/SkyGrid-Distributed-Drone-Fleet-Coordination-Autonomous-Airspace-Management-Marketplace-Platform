
# Cross-Region Recovery

## Objective

Restore selected platform capabilities in a separate region when the primary region cannot safely provide them.

## Architecture Constraints

Regional cells are independent failure domains. Cross-region recovery must respect data locality, jurisdiction, regional ownership, replication lag, and service dependency boundaries.

Do not assume globally synchronous state or distributed transactions across regions.

## Recovery Sequence

1. Declare the primary region unavailable or untrusted.
2. Determine the last known trustworthy state and replication boundaries.
3. Fence the former owner and validate enforcement across database and command paths.
4. Select the approved recovery region and compatible software/configuration versions.
5. Restore or promote authoritative data according to the configured replication strategy.
6. Record potential data gaps and the recovery point.
7. Establish regional service identity, keys, authorization, and audit connectivity.
8. Rebuild regional projections and consumers.
9. Reconcile mission state, reservations, external payment effects, and command outcomes.
10. Validate regional airspace and regulatory configuration.
11. Run operational and safety readiness tests.
12. Gradually activate approved workloads.

## Data Ownership

Cross-region recovery does not imply unrestricted cross-region writes. Each data domain must define its owner, permitted replication direction, promotion conditions, and conflict-resolution process.

Where the previous region may still accept writes, block conflicting promotion until a trustworthy fencing mechanism is in place.

## Recovery Restrictions

- Do not merge divergent mission states by last-write-wins alone.
- Do not issue commands based on stale fleet positions or outdated airspace data.
- Do not assume Kafka offsets are interchangeable across independent clusters.
- Do not restore credentials without validating revocation and key status.
- Do not resume physical operations solely because service endpoints are reachable.

## Validation

Measure data loss, replication lag, projection freshness, unresolved operations, and safety readiness. Record the new regional ownership epoch and the authority for the transition.
