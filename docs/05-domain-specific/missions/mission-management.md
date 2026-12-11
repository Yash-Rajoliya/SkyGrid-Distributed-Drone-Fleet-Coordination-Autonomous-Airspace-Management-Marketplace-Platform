# Mission Management

## 1. Purpose

Mission management coordinates the lifecycle of a requested drone operation from initial submission through planning, resource assignment, execution, completion, failure, or recovery.

A mission represents operational intent and its verified progress. It is not simply an API request or a sequence of commands.

## 2. Responsibilities

The mission domain owns:
- Mission request validation and lifecycle.
- Mission plan versions and approved execution parameters.
- Resource assignment references.
- Mission ownership and fencing metadata.
- Execution progress and transition history.
- Replanning and recovery workflows.
- Reconciliation of platform intent with telemetry and command evidence.
- Mission-level audit and operational status.

Fleet management owns drone identity and fleet state. Pilot management owns pilot eligibility. Airspace management owns airspace restrictions and reservations. The safety system owns deterministic safety evaluation at its defined enforcement boundaries.

## 3. Mission Categories

Examples include inspection, delivery, mapping, monitoring, emergency response, and other approved drone-enabled services.

Each category defines required capabilities, payload constraints, operational preconditions, allowed modes, completion criteria, and evidence requirements.

## 4. Mission Record

A mission should reference:
- Mission ID and tenant/organization.
- Owning region and shard.
- Mission type and priority.
- Request, objective, and constraints.
- Requested operating mode.
- Current lifecycle state and version.
- Assigned drones, pilots, and reservations.
- Plan version and policy references.
- Lease and fencing epoch.
- Command and telemetry references.
- Completion criteria and evidence.
- Creation, update, and relevant deadline timestamps.

Avoid embedding rapidly changing telemetry into the authoritative mission record.

## 5. Lifecycle Ownership

Only the authoritative mission owner may commit protected mission transitions. Updates use version checks and the current ownership epoch. Read replicas and event projections are not authoritative writers.

## 6. Planning and Assignment

The planner creates candidate plans and assignments from current constraints. Optimization or AI can recommend routes and resource combinations, but candidates must pass deterministic policy and safety checks.

Resource availability is a snapshot. Required resources must be revalidated and committed at the appropriate authoritative owners.

## 7. Execution

The orchestrator coordinates command intent, but the command path independently validates authorization, fencing, expiry, sequence, payload integrity, and safety requirements.

Mission state is updated from durable command evidence, telemetry, and verified transitions. Dispatching a command alone does not prove completion.

## 8. Replanning

Triggers include changed airspace restrictions, degraded drone health, resource loss, weather constraints, route invalidation, or explicit operator intervention.

A new plan receives a new version and must pass required validation. In-flight commands and physical state must be reconciled before issuing conflicting instructions.

## 9. Recovery

Recovery restores service authority and state after crashes, network partitions, region failover, or data restoration. It includes ownership verification, stale-owner fencing, pending-command reconciliation, and operational readiness checks.

## 10. Completion

Completion criteria are mission-specific and must be based on required evidence. A missing telemetry message or command acknowledgment must not automatically be interpreted as success or failure.

## 11. Observability

Monitor mission age by state, planning latency, assignment conflicts, command uncertainty, replanning frequency, recovery duration, safety rejection, and unresolved reconciliation backlog.