# Drone Capabilities

## 1. Purpose

The capability profile describes what a drone is designed and verified to do. Mission planning uses it to filter candidates before route planning and safety validation.

## 2. Capability Categories

- Airframe and propulsion class.
- Supported flight-control and navigation features.
- Payload type, payload limits, and interface compatibility.
- Communication links and supported protocols.
- Positioning and localization capability.
- Endurance and energy characteristics.
- Environmental operating limits.
- Supported autonomy features and takeover mechanisms.
- Firmware and hardware revision.
- Regulatory or operational restrictions applicable to the deployment.

## 3. Capability Evidence

A capability may be declared, device-reported, externally certified, or verified through an approved test. Store the source, verification status, version, timestamp, and applicable validity interval. Do not treat an unverified self-reported property as equivalent to a certified capability.

## 4. Capability Profile

A profile should include:
- Stable drone ID.
- Profile version.
- Capability identifiers and typed values.
- Units and measurement conditions.
- Source and verification status.
- Effective and expiry times where relevant.
- Firmware/hardware compatibility metadata.
- Change actor and audit reference.

Use explicit units and validated ranges for physical measurements.

## 5. Update Rules

Capability updates require authorization and schema validation. Safety-relevant changes trigger eligibility recomputation and may suspend active assignments pending review. Older profile versions must not overwrite newer versions.

## 6. Mission Matching

A candidate drone must satisfy the mission's hard requirements before optimization scores are considered. Soft preferences such as cost or proximity cannot compensate for missing required payload support, insufficient endurance, incompatible control mode, or a prohibited operating envelope.

## 7. AI and Optimization

AI may recommend candidate drones or identify likely capability matches. Deterministic constraints and authoritative capability evidence determine eligibility.

## 8. Acceptance Criteria

- Capability values are typed, unit-aware, versioned, and auditable.
- Unknown or stale safety-critical values fail closed for affected actions.
- Capability changes invalidate or refresh dependent eligibility projections.
- Mission services verify the relevant profile version before authorization.

## 9. Related Documents

- `fleet-capacity.md`
- `fleet-health.md`
- `../airspace/airspace-management.md`