# Workflows and State Machines

## Purpose

This directory defines durable workflow orchestration and explicit state-machine conventions for the Drone Fleet Coordination & Airspace Marketplace platform.

Workflows coordinate multi-step operations across services and external systems. State machines define which states and transitions are valid for a particular domain entity or process. They are related but distinct: a workflow may coordinate multiple state machines, while a state machine can exist without a long-running workflow.

## Scope

- Workflow engine responsibilities and execution model.
- Orchestration and choreography boundaries.
- Saga coordination and compensation.
- Long-running workflows and durable timers.
- State-machine conventions and transition validation.
- Timeouts, retries, persistence, versioning, and recovery.

## Documents

| File | Responsibility |
|---|---|
| `workflow-engine.md` | Core engine responsibilities and execution model |
| `workflow-orchestration.md` | Central coordination and service interaction |
| `saga-pattern.md` | Multi-service transactions and compensating actions |
| `long-running-workflows.md` | Durable processes that span extended periods |
| `workflow-compensation.md` | Business compensation and recovery boundaries |
| `state-machine-conventions.md` | State, event, command, and transition terminology |
| `state-transition-validation.md` | Guard conditions and invariant enforcement |
| `workflow-timeouts.md` | Deadlines, timers, expiry, and timeout handling |
| `workflow-retries.md` | Retry classification and bounded retry policies |
| `workflow-persistence.md` | Durable workflow history and checkpoints |
| `workflow-versioning.md` | Safe evolution of running workflow definitions |
| `workflow-recovery.md` | Restart, reconciliation, and safe continuation |

## Core principles

1. Workflow state is durable and recoverable.
2. Each state transition has explicit guards and observable outcomes.
3. Cross-service workflows use idempotent activities and explicit compensation where possible.
4. A timeout means an outcome may be unknown; it does not prove an operation failed.
5. Workflow retries do not automatically authorize repeated external or physical effects.
6. Mission ownership and fencing must be validated before mission state is mutated.
7. AI agents may propose plans or recommendations but cannot bypass workflow guards or deterministic safety.
8. Recovery reconciles durable records with external evidence before resuming work.

## Relationship to event-driven architecture

Events trigger or inform workflow transitions. Workflow engines persist progress and coordinate activities. The event broker does not itself provide the full business workflow state, compensation logic, or safety authorization.

See `docs/15-event-driven-architecture/` for event contracts and delivery guarantees.