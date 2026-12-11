# Fleet Health

## 1. Purpose

Fleet Health provides an explainable operational view of fleet readiness using telemetry, diagnostic information, lifecycle state, maintenance status, and policy.

## 2. Health Dimensions

- Connectivity and last-seen freshness.
- Telemetry sequence continuity.
- Battery or energy reserve.
- Flight-controller and subsystem diagnostics.
- Navigation and positioning quality.
- Firmware and capability compatibility.
- Maintenance status.
- Security posture.
- Active restrictions and mission assignment state.

## 3. Health Classification

Suggested aggregate classes:
- `HEALTHY`
- `DEGRADED`
- `UNAVAILABLE`
- `UNKNOWN`

The aggregate class must not conceal the underlying dimensions or their freshness. `UNKNOWN` is distinct from healthy and is the default when required evidence is absent.

## 4. Evaluation

1. Read the latest trusted telemetry and diagnostics.
2. Verify source identity, schema, sequence, and timestamp plausibility.
3. Evaluate freshness against a policy configured for the operation.
4. Apply deterministic thresholds and device-specific rules.
5. Combine dimensions according to documented policy.
6. Store a versioned health snapshot with evidence references.
7. Publish a health-change event when the effective classification changes.

## 5. Safety and Eligibility

Fleet health is an input to eligibility, not a flight authorization. A healthy aggregate does not guarantee safe operation in the current weather, airspace, route, or mission context. Missing or stale safety-critical inputs block the affected operation.

## 6. Data Freshness

Every health response should include `evaluated_at`, `source_observed_at`, freshness status, and policy version. Different operations may require different freshness windows; no universal threshold should be assumed without validation.

## 7. Failure Handling

If telemetry is stale, conflicting, or invalid, classify the affected dimensions as unknown or degraded and apply the corresponding assignment policy. Do not continue reporting a cached healthy state without a visible stale indicator.

## 8. Observability

Track unknown-health ratio, stale telemetry count, health evaluation lag, fault classification, and time to reflect a critical fault.

## 9. Related Documents

- `drone-lifecycle.md`
- `drone-capabilities.md`
- `fleet-capacity.md`
- `../../03-data/telemetry-data-model.md`