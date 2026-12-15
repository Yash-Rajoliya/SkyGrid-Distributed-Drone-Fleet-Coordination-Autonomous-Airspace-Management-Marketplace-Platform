# End-to-End Testing

## 1. Purpose

Verify complete user and system workflows across service boundaries, persistence, event processing and state reconciliation.

## 2. Core Workflows

1. Register and verify a drone.
2. Register a pilot and validate certification.
3. Publish a marketplace listing and evaluate a reservation.
4. Create a mission and request candidate resources.
5. Generate a route and validate airspace feasibility.
6. Pass authorization and deterministic safety gates.
7. Dispatch a simulated command and process its receipt.
8. Update mission state from trusted telemetry.
9. Replan following a restriction or resource change.
10. Trigger human takeover or emergency handling.
11. Recover a mission after a worker or cell failure.
12. Complete, cancel or reconcile a mission with a verified outcome.

## 3. Test Environment

Use simulated drones and synthetic airspace unless a separately approved hardware test is intended. Use isolated accounts, test credentials and deterministic test fixtures.

## 4. Assertions

Assert both the final state and important intermediate invariants: ownership, reservations, authorization versions, command sequence, event identity, audit records and mode transitions.

A UI message that says "command sent" must not be treated as proof that the drone executed it.

## 5. Asynchronous Workflows

Use bounded polling or event-driven test synchronization. Avoid arbitrary long sleeps. Define explicit test deadlines and capture diagnostic state when a workflow exceeds them.

## 6. Failure Scenarios

Inject timeouts after persistence, lost acknowledgements, duplicate events, delayed telemetry, service restarts and reservation conflicts. Verify that the system records uncertainty and reconciles instead of repeating irreversible actions.

## 7. Evidence

Capture correlation IDs, mission state history, command metadata, event sequence, traces and simulator output. Remove secrets and sensitive payloads from artifacts.

## 8. Acceptance

An end-to-end scenario passes only when all required invariants hold across the complete workflow, including recovery and terminal-state semantics.