
# Global Route Planning

## 1. Purpose

Global planning identifies broad candidate paths between mission origin and destination. It considers large-scale geography, regional boundaries, approved airspace structures, mission objectives, and high-level resource constraints.

It reduces the search space for subsequent regional and local planning.

## 2. Responsibilities

- Identify candidate high-level paths.
- Determine relevant regional planning boundaries.
- Evaluate broad airspace feasibility.
- Estimate route distance, duration, and energy.
- Identify required corridors or airspace reservations.
- Provide alternative candidates where feasible.
- Attach source and constraint versions to planning results.

## 3. Inputs

- Mission origin and destination.
- Mission time window.
- Approved operating region.
- High-level vehicle capability profile.
- Applicable geographic restrictions.
- Available corridor and airspace metadata.
- Mission priority and planning objectives.

## 4. Planning Approach

Global planning may use:

- Geographic graph search.
- Hierarchical routing graphs.
- Cost-based path selection.
- Constraint-aware optimization.
- Precomputed geographic indexes.

The planning graph may represent regions, corridor entry and exit points, approved transition points, or other planning abstractions.

## 5. Candidate Evaluation

Candidate routes may be ranked using:

- Distance.
- Estimated duration.
- Energy consumption.
- Constraint complexity.
- Number of regional transitions.
- Availability of required corridors.
- Uncertainty and data freshness.

Weights and hard constraints must be versioned and approved. A low-cost candidate must not override a mandatory safety constraint.

## 6. Regional Boundaries

When a route crosses regional boundaries, the global planner identifies candidate transition points and required handoff metadata.

A global route does not grant cross-region execution authority. Regional cells must independently validate their assigned route segments.

## 7. Outputs

- Candidate high-level route.
- Regional segments.
- Estimated cost and duration.
- Required corridor references.
- Constraint and policy versions.
- Known infeasibility reasons.
- Planning provenance.

## 8. Failure Handling

If geographic data, regional metadata, or critical restrictions are unavailable, the planner must not assume unrestricted passage. It should return an explicit degraded, rejected, or indeterminate result.

## 9. Testing

Test regional boundary handling, disconnected planning graphs, invalid geometry, stale restrictions, candidate ranking, and deterministic output for fixed inputs.
