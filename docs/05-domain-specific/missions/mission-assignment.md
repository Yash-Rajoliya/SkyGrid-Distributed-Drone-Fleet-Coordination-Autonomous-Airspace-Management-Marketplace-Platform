# Mission Assignment

## 1. Purpose

Assign eligible drones, pilots, and other required resources to a mission while preserving capacity, compatibility, locality, and safety constraints.

## 2. Assignment Inputs

- Mission requirements and priority.
- Drone capabilities, payload limits, health, and availability.
- Pilot eligibility, certification, and availability when required.
- Service area and airspace constraints.
- Reservation and slot commitments.
- Operating mode and supervision requirements.
- Resource freshness and authoritative versions.
- Regional workload and applicable policy.

## 3. Candidate Generation

Generate candidate assignments from validated resource snapshots. Optimization services may rank candidates according to suitability, cost, distance, workload, or other approved objectives.

Candidate scores are advisory and cannot override hard eligibility constraints.

## 4. Validation

Reject candidates that violate capability requirements, authorization, required certifications, capacity, operating-mode policy, or applicable restrictions.

Before committing an assignment, revalidate critical state against the authoritative owners.

## 5. Reservation and Commit

Use a durable assignment workflow with stable IDs and idempotency keys. Acquire required reservations before committing a ready-to-execute assignment.

Where several resource owners participate, handle partial holds and failures with explicit compensation.

## 6. Assignment Changes

Replacement or reassignment must consider in-flight commands, current physical state, ownership epochs, and existing reservations. Do not assume that removing a resource from a database record cancels its physical activity.

## 7. Fairness and Utilization

Use approved policies to balance utilization, workload, operator preferences, and priority. Ensure repeated failures or low-ranked resources do not create unbounded retries or starvation.

## 8. Observability

Track candidate rejection reasons, assignment latency, resource conflicts, reassignment frequency, and utilization by region and resource class.

## 9. Acceptance Criteria

- Only eligible resources can be assigned.
- Concurrent assignments cannot consume exclusive capacity twice.
- Reassignment reconciles prior activity before issuing conflicting commands.
- Assignment decisions are reproducible from stored inputs and policy versions.