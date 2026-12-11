
# Global vs Regional Responsibilities

## 1. Purpose

This document defines responsibility boundaries between global coordination capabilities and regional operational cells.

The division is intended to support governance and cross-region visibility without imposing unnecessary global latency or shared failure risk on local operations.

## 2. Responsibility Matrix

| Capability | Global responsibility | Regional responsibility |
|---|---|---|
| Identity | Identity integration standards and tenant-level governance | Validate applicable identity and authorization context for local operations |
| Policy | Publish approved, versioned policy | Validate, apply, and report active policy version |
| Fleet visibility | Aggregate authorized fleet-wide views | Maintain authoritative regional fleet state |
| Mission state | Cross-region coordination where required | Own mission lifecycle and local execution state assigned to the region |
| Airspace | Cross-region coordination standards and approved shared metadata | Maintain regional restrictions, capacity, and reservations within its scope |
| Planning | Shared algorithms, constraints, and versioned models where appropriate | Execute planning with current regional operational inputs |
| Safety | Govern policy standards and approval process | Enforce applicable safety gates for local operations |
| Commands | Define common command-security standards | Authorize and track commands through the approved regional execution path |
| Telemetry | Cross-region aggregation and governance | Ingest and process regional telemetry |
| Events | Define common event standards and cross-region contracts | Publish and consume events within assigned ownership boundaries |
| Audit | Governance, access standards, and permitted cross-region reporting | Record regional operational evidence |
| Recovery | Define cross-region recovery policy | Execute regional recovery and reconcile local state |
| Capacity | Global planning and budget oversight | Measure and manage cell-level utilization and overload |

The exact allocation of a domain may change based on deployment and ownership decisions. Any change must be explicit.

## 3. Global Coordination Constraints

Global components should not:
- Become implicit writers for all regional operational entities.
- Require every command to pass through a single global synchronous service.
- Override regional safety enforcement.
- Treat aggregated or delayed projections as current authoritative state.
- Transfer mission ownership without the defined protocol.

## 4. Regional Autonomy Constraints

Regional cells must not:
- Invent permissive policy when required policy is missing.
- Assume stale global data remains valid indefinitely.
- Claim ownership of a mission without fencing and reconciliation.
- Execute commands outside their authorization and safety boundaries.
- Publish cross-region state changes without a documented contract.

## 5. Cross-Region Operations

Cross-region transfers require an explicit workflow that identifies the source and target cells, authoritative state, ownership transfer point, pending commands, current telemetry, and recovery behavior.

Global visibility may show a transfer request or aggregated status, but the authoritative workflow must determine when ownership actually changes.

## 6. Verification

Test global-service outages, stale global projections, partial policy distribution, regional isolation, and cross-region ownership transfer.

## 7. Acceptance

Every capability must have a documented global/regional owner, data authority, and failure policy before cross-region production use.
