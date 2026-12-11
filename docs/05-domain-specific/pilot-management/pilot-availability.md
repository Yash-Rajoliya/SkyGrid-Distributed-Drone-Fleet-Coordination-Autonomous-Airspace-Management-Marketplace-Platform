# Pilot Availability

## 1. Purpose

Pilot Availability represents declared and verified time windows during which a pilot may be considered for a duty. It is an input to scheduling, not proof of real-time readiness.

## 2. Availability Record

Store pilot ID, start/end times, time zone or normalized UTC representation, availability type, declared source, status, version, and update timestamp.

## 3. Availability Types

Possible types include `AVAILABLE`, `UNAVAILABLE`, `ON_DUTY`, `ON_BREAK`, and `UNKNOWN`. Exact types and any duty-duration constraints must follow the operational policy and applicable regulations.

## 4. Evaluation

For a proposed assignment:
1. Normalize the requested time window.
2. Check that the availability interval covers the full required duty.
3. Check existing and tentative assignments.
4. Apply required rest, duty, and scheduling restrictions.
5. Verify current restrictions and assignment eligibility.
6. Return a versioned result with reasons and freshness.

## 5. Time and Concurrency

Use timezone-aware timestamps and explicit daylight-saving handling for user-entered schedules. Store authoritative instants consistently. Avoid relying on client-local clocks for overlap decisions.

## 6. Changes During Operations

A pilot can become unavailable after assignment. Availability changes trigger reassessment, but the system must not silently remove a required pilot from an active mission. Mission orchestration manages the resulting contingency.

## 7. Acceptance Criteria

- Overlap calculations are deterministic.
- Concurrent requests cannot overbook the same protected duty interval.
- Stale availability is visibly marked.
- Availability changes produce auditable events.

## 8. Related Documents

- `pilot-assignment.md`
- `pilot-authorization.md`