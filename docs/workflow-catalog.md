
# Workflow Catalog

## 1. Purpose

This catalog inventories important cross-service workflows and identifies their coordinating authority, major steps, and failure concerns.

Detailed behavior belongs in the domain-specific workflow documents. The catalog should link to those documents as they are authored.

## 2. Workflow inventory

| ID | Workflow | Coordinating authority | Major participants | Primary failure concerns |
|---|---|---|---|---|
| WF-001 | Drone registration | Fleet service | Identity, fleet, audit | Duplicate registration, invalid identity, partial provisioning |
| WF-002 | Pilot eligibility evaluation | Pilot service or assignment workflow | Identity, certification records, mission | Expired or revoked certification, stale availability |
| WF-003 | Airspace reservation | Airspace reservation workflow | Airspace, restrictions, conflict checks | Concurrent allocation, stale restrictions, reservation expiry |
| WF-004 | Marketplace reservation | Marketplace workflow | Listings, airspace, payment integration, audit | Payment/booking divergence, duplicate requests |
| WF-005 | Mission creation and validation | Mission orchestrator | Fleet, pilot, airspace, planning | Missing prerequisites, invalid mission constraints |
| WF-006 | Mission assignment | Mission orchestrator | Fleet, pilot, optimizer, ownership mechanism | Competing assignments, stale ownership, unavailable resources |
| WF-007 | Route planning and approval | Mission/planning workflow | Planning, airspace, weather, conflict, safety | Invalid route, stale inputs, planner timeout |
| WF-008 | Command authorization and delivery | Command service | Mission, identity, safety, signing, drone connection | Expired command, duplicate delivery, unknown outcome |
| WF-009 | Mission execution monitoring | Mission orchestrator | Telemetry gateway, processor, command service | Missing telemetry, stale state, inconsistent acknowledgments |
| WF-010 | Mission replanning | Mission orchestrator | Planning, conflict, airspace, safety, command | Superseded route, conflicting command sequence |
| WF-011 | Human takeover | Authorized control workflow | Operator identity, mission, safety, command | Race with AI action, delayed command, lost connectivity |
| WF-012 | Emergency response | Safety/command workflow | Safety, command, telemetry, operator notification | Partial response, stale observations, preemption failure |
| WF-013 | Telemetry ingestion and processing | Telemetry pipeline | Gateway, Kafka, processor, storage sinks | Overload, malformed messages, duplicate delivery |
| WF-014 | Event replay and recovery | Owning service with replay tooling | Kafka, source of truth, consumers, audit | Duplicate effects, out-of-order replay, stale projections |
| WF-015 | Payment reconciliation | Marketplace/payment workflow | Payment provider, marketplace records, audit | Unknown provider result, duplicate capture/refund |
| WF-016 | Mission ownership transfer | Mission ownership protocol | Source cell, target cell, regional coordination | Split-brain ownership, stale lease, incomplete handoff |
| WF-017 | Regional recovery | Regional recovery workflow | Deployment, data stores, mission ownership, operations | Data divergence, unsafe ownership reassignment |
| WF-018 | Backup restoration | Disaster recovery process | Backup storage, databases, operations | Incomplete restore, stale data, unreconciled external effects |

## 3. Workflow design requirements

Every material workflow must document:

- Trigger and initiating actor.
- Preconditions and authorization.
- Coordinating service or orchestration mechanism.
- Ordered steps and state transitions.
- Synchronous calls and asynchronous events.
- Idempotency keys and duplicate-handling rules.
- Timeout, retry, and unknown-outcome behavior.
- Compensation or recovery actions.
- Audit and observability requirements.
- Safety gates and human-intervention rules where relevant.
- Success criteria and terminal outcomes.

## 4. Cross-service consistency

A multi-service workflow must not assume that a sequence of independent service calls is an atomic transaction. Use explicit workflow state, idempotent steps, durable events, and compensating actions where appropriate.

Compensation does not necessarily reverse physical actions. If a drone has already acted, the recovery path may require a new safe action rather than a database rollback.

## 5. Workflow orchestration

Mission lifecycle and other long-running operational workflows should have an identified coordinator and persisted progress. Avoid relying solely on in-memory process state or undocumented event chains.

Use a saga or equivalent compensation pattern when multiple independently owned services must participate in a business transaction. Record unresolved steps and provide a controlled reconciliation mechanism.

## 6. Safety-sensitive workflow rules

- Safety validation must occur before command authorization for the applicable command class.
- A command delivery timeout must not be interpreted as proof of non-execution.
- Takeover and emergency actions must preempt lower-priority work according to defined rules.
- A replacement route or command must be versioned and checked against current constraints.
- Recovery must re-evaluate the current state instead of blindly replaying stale physical instructions.

## 7. Maintenance

New cross-service workflows must receive a workflow ID, be added to this catalog, and be reflected in relevant state-machine, API, event, test, and operational documentation.
