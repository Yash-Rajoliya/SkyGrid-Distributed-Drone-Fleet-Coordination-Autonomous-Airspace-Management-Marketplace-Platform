# State Machine Conventions

## 1. Purpose

State-machine conventions standardize how the platform defines entity states, events, commands, guards, transitions, and terminal outcomes.

Consistent state-machine design makes domain behavior testable, auditable, and easier to recover after failures.

## 2. Terminology

- **State:** A named condition of an entity or workflow.
- **Transition:** A permitted movement from one state to another.
- **Trigger:** An event, command, timer, or operator action that proposes a transition.
- **Guard:** A predicate that must be true before the transition is allowed.
- **Action:** A bounded effect performed as part of or after a transition.
- **Invariant:** A condition that must remain true across all valid transitions.
- **Terminal state:** A state from which ordinary forward progression is not allowed.
- **Recovery transition:** An explicit transition used to resolve an interrupted or inconsistent process.

## 3. State naming

Use stable, explicit uppercase identifiers in persisted state values, such as `PLANNING`, `AWAITING_RESOURCES`, `EXECUTING`, or `RECONCILIATION_REQUIRED`.

Avoid ambiguous values such as `DONE`, `OK`, or `ERROR` when they do not describe the business condition precisely.

## 4. Transition definition

Every transition should specify:

- Source state.
- Trigger.
- Guard conditions.
- Resulting state.
- Durable writes.
- Events emitted.
- External side effects, if any.
- Timeout and retry behavior.
- Authorization requirements.
- Audit fields.
- Recovery behavior.

## 5. Commands and events

Commands request transitions or actions. Events record facts or observations. A command may be rejected, accepted for processing, or completed; those outcomes must be represented distinctly.

For example, `StartMission` is a request, while `MissionExecutionStarted` is a fact that must be supported by the domain's defined evidence.

## 6. Terminal states

Terminal states are domain-specific. Cancellation, failure, and completion may have different business meanings and different allowable follow-up actions.

Do not permit a terminal-state transition merely because an event arrived late. A new lifecycle may require a new entity or an explicit reopening transition.

## 7. Unknown and indeterminate outcomes

Use explicit states such as `RECONCILIATION_REQUIRED` when the system cannot establish the result of an external action. Do not silently map unknown to success, failure, or safe.

## 8. Concurrency

Use aggregate versions, compare-and-set updates, database constraints, and ownership fencing where appropriate. A stale worker must not commit a transition based on an outdated state snapshot.

## 9. Diagram conventions

State diagrams should show:

- Initial state.
- Valid transitions and their triggers.
- Guard conditions for critical transitions.
- Terminal states.
- Error, timeout, and recovery paths.
- Explicit indeterminate outcomes where external effects may be uncertain.

## 10. Testing

Every transition requires positive and negative tests. Validate illegal transitions, duplicate triggers, concurrent updates, stale events, timeouts, and recovery from partially completed effects.