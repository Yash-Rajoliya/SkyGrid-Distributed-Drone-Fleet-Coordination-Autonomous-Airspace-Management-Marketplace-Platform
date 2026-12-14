
# Regional Route Planning

## 1. Purpose

Regional planning refines global candidate routes using the authoritative operational constraints of a particular regional cell.

It converts broad route segments into regionally feasible trajectories that can be passed to corridor and local planning.

## 2. Responsibilities

- Validate regional airspace and jurisdictional constraints.
- Incorporate current restrictions and corridor definitions.
- Evaluate regional weather and operating conditions.
- Refine route geometry and timing.
- Evaluate regional conflict and capacity constraints.
- Identify entry and exit handoff points.
- Bind planning results to regional data versions.

## 3. Regional Authority

The regional cell is authoritative for the regional operational state within its defined scope.

Regional planning must use the designated authoritative sources for:

- Airspace geometry and restrictions.
- Corridor definitions and availability.
- Reservation state.
- Regional operating policies.
- Mission and resource state.

Global metadata may help locate or route a request, but it cannot silently override regional operational authority.

## 4. Planning Workflow

1. Receive a global candidate segment.
2. Validate mission and drone context.
3. Resolve the applicable regional airspace version.
4. Apply time-dependent restrictions.
5. Evaluate corridor and capacity constraints.
6. Generate regional candidate segments.
7. Evaluate conflicts and vehicle constraints.
8. Return feasible alternatives and provenance.

## 5. Regional Handoff

A route that crosses regional boundaries must include explicit transition metadata.

The receiving cell must validate:

- Its authority over the destination segment.
- Current airspace and policy versions.
- Mission and resource eligibility.
- Handoff ownership and fencing state.
- Pending command reconciliation requirements.

A route transition does not independently transfer mission ownership.

## 6. Degraded Operation

If critical regional dependencies are unavailable:

- Do not assume that restrictions have disappeared.
- Mark affected results indeterminate where necessary.
- Avoid generating execution-ready commands.
- Preserve the current mission and route versions.
- Escalate or wait for authoritative data according to policy.

## 7. Outputs

- Regional route geometry and timing.
- Applicable airspace and policy versions.
- Corridor dependencies.
- Conflict evaluation reference.
- Regional entry and exit metadata.
- Feasibility status and rejection reasons.

## 8. Testing

Test regional isolation, stale policy versions, changing restrictions, handoff boundaries, concurrent reservations, and regional dependency failures.
