# Conflict Resolution

## 1. Purpose

Conflict Resolution coordinates candidate actions to mitigate detected or predicted conflicts while preserving mission integrity, regional authority, and mandatory safety constraints.

The service proposes or coordinates alternatives. It must not directly bypass mission orchestration or command-safety controls.

## 2. Resolution Options

Depending on the operating context and approved policy, alternatives may include:

- Changing route geometry.
- Adjusting timing or speed within permitted limits.
- Selecting another corridor.
- Changing altitude within authorized limits.
- Reordering or delaying a mission.
- Holding, diverting, or recovering through an approved procedure.
- Requesting authorized human intervention.

Not every option is available to every vehicle or operating mode.

## 3. Inputs

Inputs include the conflict assessment, current mission and route versions, involved trajectory versions, resource reservations, vehicle maneuverability, applicable policies, and outstanding command state.

## 4. Resolution Workflow

1. Validate the conflict assessment and its freshness.
2. Identify all affected missions and shared resources.
3. Determine ownership and current execution state.
4. Generate candidate mitigation strategies.
5. Reject candidates that violate mandatory constraints.
6. Evaluate the remaining candidates for effectiveness and operational cost.
7. Coordinate changes involving multiple missions.
8. Revalidate the selected candidate with the safety engine.
9. Commit the required route, timing, or resource changes through authoritative services.
10. Reconcile outstanding commands before dispatching replacements.
11. Observe execution and verify mitigation.
12. Keep the conflict open if mitigation is unconfirmed.

## 5. Multi-Mission Coordination

A change to one route can create a new conflict for another mission. The resolver must evaluate affected trajectories together and avoid independent commits that invalidate one another.

Shared-resource updates require authoritative reservation checks and concurrency-safe commits.

## 6. Active-Flight Constraints

An active conflict may require an immediate approved response. The platform must not wait for a lengthy optimization cycle when the applicable safety policy requires a faster action.

Emergency behavior remains bounded by authorized procedures and vehicle capabilities.

## 7. Unknown Command Outcomes

A timeout does not prove that a previous command failed. Reconcile command receipts and telemetry before issuing potentially conflicting replacements.

## 8. Closure Criteria

Close a conflict only when the configured evidence demonstrates mitigation or an authorized disposition explicitly permits closure. Preserve unresolved and indeterminate outcomes as such.

## 9. Metrics

Measure time to mitigation, candidate rejection reasons, recurrence rate, resolution success, collateral conflicts, and unresolved duration.