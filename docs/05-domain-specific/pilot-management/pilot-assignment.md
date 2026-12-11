# Pilot Assignment

## 1. Purpose

Pilot Assignment binds an eligible pilot to a mission or explicitly defined control/supervision duty for a bounded period.

## 2. Assignment Record

Include assignment ID, pilot ID, mission ID, role, region, time window, status, required qualifications, assignment version, and audit references.

## 3. Assignment Workflow

1. Receive an idempotent assignment request.
2. Resolve the mission, operating mode, drone requirements, and duty.
3. Verify the pilot's organizational authorization.
4. Evaluate current certification, restrictions, and availability.
5. Check overlapping assignments and duty constraints.
6. Reserve the assignment atomically.
7. Confirm the assignment and publish an event.
8. Revalidate before activation.
9. Monitor required connectivity and readiness for control or takeover.
10. Release the assignment when the duty ends or is cancelled.

## 4. Concurrency

The authoritative assignment store must prevent conflicting active reservations under the defined scheduling policy. Use transaction constraints, version checks, or a dedicated scheduling authority. An eventually consistent availability projection alone cannot prevent double booking.

## 5. Operating Modes

Human-controlled and semi-autonomous missions require the pilot roles defined by the operating policy. Fully autonomous missions may not require continuous piloting, but any mandated remote supervision or takeover coverage must still be satisfied.

## 6. Reassignment

Reassignment must validate the replacement before removing the previous assignment when safe to do so. For urgent safety-driven changes, follow the approved transition procedure and preserve an audit trail. Do not assume the old pilot's release proves control has transferred successfully.

## 7. Failure Handling

If the assigned pilot becomes unavailable during a mission, the orchestration workflow follows the mission's contingency policy: establish a qualified replacement, enter an approved degraded mode, or initiate a safe abort/hold procedure. The specific response depends on the operation and must not be guessed by the assignment service.

## 8. Acceptance Criteria

- No conflicting assignment can be committed under the defined rules.
- Assignment activation revalidates certification and restrictions.
- Control transfer has explicit acknowledgement and state reconciliation.
- Retries do not create duplicate assignments.

## 9. Related Documents

- `pilot-availability.md`
- `pilot-certification.md`
- `pilot-authorization.md`