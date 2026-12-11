# Priority Resolution

## 1. Purpose

Priority Resolution coordinates competing missions or requests when they cannot all proceed under current capacity, timing, or safety constraints.

Priority influences scheduling among eligible alternatives. It never overrides mandatory safety constraints or grants permission to enter restricted airspace.

## 2. Priority Inputs

The priority policy may consider:

- Safety and emergency classification.
- Legally or operationally mandated precedence.
- Mission service commitments.
- Time sensitivity and deadlines.
- Resource availability.
- Consequences of delay.
- Fairness and starvation prevention.
- Existing reservations and execution state.

The precedence order must be explicitly approved and versioned rather than inferred from arbitrary score weights.

## 3. Separation of Safety and Scheduling

Safety determines which options are permissible. Priority Resolution chooses among options that remain permissible.

An urgent mission does not automatically make an infeasible route or unsafe command acceptable.

## 4. Resolution Workflow

1. Identify the conflicting missions and shared resource.
2. Load authoritative mission and reservation versions.
3. Apply mandatory safety and legal precedence rules.
4. Identify feasible scheduling and routing alternatives.
5. Rank alternatives using the approved priority policy.
6. Evaluate delay, fairness, and resource consequences.
7. Commit changes using concurrency-safe reservations.
8. Revalidate affected routes and safety conditions.
9. Notify affected mission owners and record the outcome.

## 5. Fairness and Starvation

Where policy allows, use aging, bounded priority boosts, or service-class guarantees to avoid indefinite starvation. Such mechanisms cannot override emergency precedence or safety requirements.

## 6. Already-Executing Missions

Changing a queued mission's priority is different from interrupting an active flight. Active missions require explicit impact analysis, command reconciliation, and approved transition procedures.

## 7. Audit

Record policy version, input priorities, applicable precedence rules, selected outcome, rejected alternatives, and the effect on each mission.

## 8. Testing

Test equal priorities, deadline collisions, emergency requests, fairness over time, stale reservation data, and concurrent scheduling decisions.