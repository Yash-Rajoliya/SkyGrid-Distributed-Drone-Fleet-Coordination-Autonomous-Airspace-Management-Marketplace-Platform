
# Route Planning

## 1. Overview

The Route Planning domain is responsible for generating, evaluating, validating, and maintaining safe and feasible flight trajectories for individual drones and coordinated fleets.

It transforms mission requirements, drone capabilities, airspace constraints, environmental conditions, energy estimates, and traffic information into versioned route candidates.

Route planning is a hierarchical process that operates across multiple spatial and temporal scales:

1. Global planning
2. Regional planning
3. Corridor planning
4. Local planning

Each stage progressively refines the trajectory while preserving the constraints and assumptions established by upstream planning stages.

Route planning is a decision-support capability. A generated or reserved route does not independently grant permission to fly. Execution remains subject to policy evaluation, deterministic safety validation, authorization, command signing, and operational controls.

## 2. Objectives

The route-planning subsystem must:

- Generate feasible four-dimensional trajectories.
- Support global, regional, corridor, and local route planning.
- Respect airspace restrictions, geographic boundaries, altitude limits, and temporal constraints.
- Account for drone capabilities, payload, battery state, and energy requirements.
- Incorporate weather conditions and uncertainty.
- Evaluate predicted conflicts with other drones and restricted airspace.
- Support dynamic replanning when operational conditions change.
- Maintain immutable route versions and traceable planning decisions.
- Coordinate with regional cells and authoritative airspace services.
- Support scalable planning for individual missions and large fleets.

## 3. Architectural Position

Route planning operates between mission orchestration, airspace management, fleet management, and mission execution.

### 3.1 Upstream Dependencies

| Dependency | Responsibility |
|---|---|
| Mission Orchestrator | Provides mission objectives, origin, destination, timing, and mission state. |
| Fleet Management | Provides drone identity, availability, capabilities, and operational status. |
| Airspace Management | Provides geographic restrictions, corridors, reservations, and applicable policies. |
| Telemetry Platform | Provides current and historical drone state and environmental observations. |
| Weather Services | Provide forecasts, observations, and weather-related constraints. |
| Conflict Engine | Provides predicted conflict assessments and mitigation constraints. |
| Fleet Optimization | Provides assignment and resource-allocation recommendations. |

### 3.2 Downstream Consumers

| Consumer | Responsibility |
|---|---|
| Mission Orchestrator | Stores route references and coordinates route activation. |
| Airspace Management | Processes corridor and capacity reservation requests. |
| Conflict Management | Evaluates trajectory conflicts and mitigation candidates. |
| Safety Engine | Performs authoritative safety validation. |
| Command Gateway | Enforces authorization, command sequencing, signing, and delivery controls. |
| Operations Console | Displays route candidates, changes, validation results, and execution status. |
| Observability Platform | Records planning performance, failures, and decision traces. |

## 4. Route Planning Architecture

The subsystem uses a hierarchical planning architecture.

### 4.1 Global Planner

The global planner determines a high-level path between the mission origin and destination.

Responsibilities:

- Evaluate large-scale geographic feasibility.
- Identify candidate regions and airspace corridors.
- Consider mission objectives and broad operational constraints.
- Estimate high-level distance, duration, and energy cost.
- Produce candidate paths for regional refinement.

The global planner does not independently determine local flight commands or authorize mission execution.

### 4.2 Regional Planner

The regional planner refines global paths within the authority and operating context of individual regional cells.

Responsibilities:

- Evaluate regional airspace restrictions and policies.
- Refine route geometry and altitude profiles.
- Coordinate regional boundary crossings.
- Incorporate regional weather and capacity information.
- Produce regional trajectory segments.
- Report infeasible segments and constraints to the upstream planner.

Regional planning must respect the authoritative ownership of regional airspace and operational state.

### 4.3 Corridor Planner

The corridor planner evaluates predefined or dynamically available airspace corridors.

Responsibilities:

- Identify corridors compatible with the drone and mission.
- Evaluate corridor geometry and altitude compatibility.
- Check effective time windows.
- Evaluate capacity and reservation availability.
- Consider corridor restrictions and policy constraints.
- Return feasible corridor-constrained route candidates.

A corridor reservation represents a capacity or scheduling commitment. It is not flight authorization.

### 4.4 Local Planner

The local planner handles short-horizon trajectory refinement and replanning.

Responsibilities:

- Incorporate recent telemetry and environmental observations.
- Evaluate nearby obstacles and changing constraints.
- Respond to conflict-engine results.
- Generate short-horizon alternative trajectories.
- Request validation of proposed route changes.
- Preserve active mission and command-state consistency.

Local replanning must not directly replace an active route without the required validation and activation workflow.

## 5. Four-Dimensional Trajectory Model

Routes are represented as four-dimensional trajectories:

- Latitude
- Longitude
- Altitude
- Time

A trajectory is represented as an ordered sequence of time-associated spatial points, with associated metadata and uncertainty.

A conceptual representation is:

`Trajectory = [(latitude, longitude, altitude, timestamp), ...]`

### 5.1 Spatial Reference

Every trajectory must identify:

- Coordinate reference system.
- Horizontal coordinate units and interpretation.
- Altitude datum and reference.
- Geographic precision and rounding rules.
- Geometry version and provenance.

Altitude values must not be compared across incompatible datums without an explicit transformation.

### 5.2 Temporal Reference

Trajectory timestamps must use a consistent time standard.

The representation must define:

- Timestamp precision.
- Time synchronization assumptions.
- Interpolation behavior between points.
- Validity interval.
- Timing uncertainty.
- Handling of delayed or out-of-order observations.

### 5.3 Uncertainty

Planning inputs may contain uncertainty caused by:

- Position measurement error.
- Weather forecast uncertainty.
- Timing and communication delays.
- Drone performance variation.
- Environmental observations.
- Predicted traffic movement.

Uncertainty must be propagated into relevant feasibility and safety evaluations. Missing or stale information must not be treated as evidence that a route is safe.

## 6. Route Planning Inputs

The planning subsystem consumes versioned inputs from authoritative services.

| Input | Description |
|---|---|
| Mission Requirements | Origin, destination, objectives, deadlines, priorities, and constraints. |
| Drone Capabilities | Flight envelope, payload limits, endurance, and supported operating conditions. |
| Drone State | Position, altitude, velocity, battery state, health, and operating mode. |
| Airspace State | Restrictions, boundaries, corridors, capacity, and effective time windows. |
| Weather State | Forecasts, observations, provenance, and uncertainty. |
| Traffic State | Relevant active and predicted drone trajectories. |
| Energy Model | Drone-specific energy consumption and reserve estimates. |
| Policy Context | Applicable jurisdictional, organizational, and mission policies. |

Planning decisions should record the versions or timestamps of material inputs so that the resulting route can be audited and evaluated later.

## 7. Route Planning Constraints

### 7.1 Geographic Constraints

- Permitted operating boundaries.
- Restricted and prohibited areas.
- Geographic exclusion zones.
- Terrain and obstacle information.
- Regional jurisdiction boundaries.

### 7.2 Altitude Constraints

- Minimum and maximum operating altitudes.
- Corridor-specific altitude limits.
- Altitude datum compatibility.
- Vertical separation requirements.
- Drone-specific operating limits.

### 7.3 Temporal Constraints

- Mission time windows.
- Corridor availability windows.
- Airspace restriction effective intervals.
- Reservation validity.
- Predicted traffic occupancy.
- Environmental data validity.

### 7.4 Vehicle Constraints

- Drone type and capability.
- Payload and weight.
- Battery health and usable capacity.
- Flight endurance.
- Environmental operating envelope.
- Current operational state.

### 7.5 Safety Constraints

- Applicable separation requirements.
- Obstacle clearance.
- Restricted airspace avoidance.
- Conflict mitigation requirements.
- Emergency and contingency constraints.
- Approved safety policies.

Numeric limits and thresholds must be sourced from approved operational policies, vehicle specifications, and applicable regulatory requirements rather than embedded as universal assumptions.

## 8. Route Cost and Optimization

The planner evaluates candidate trajectories using configurable objectives.

Possible cost dimensions include:

- Travel distance.
- Estimated flight duration.
- Energy consumption.
- Weather exposure.
- Airspace availability.
- Congestion and predicted conflicts.
- Operational cost.
- Mission priority and deadline feasibility.

A conceptual objective function is:

`Route Cost = f(distance, duration, energy, weather, congestion, operational constraints)`

The actual optimization strategy may use weighted objectives, constrained optimization, or multi-objective ranking.

Hard safety and policy constraints must never be weakened merely to improve an optimization score.

Optimization results are candidate recommendations. They do not replace authoritative safety or authorization decisions.

## 9. Battery-Aware Routing

Battery-aware routing evaluates whether a candidate trajectory can be completed within the drone's usable energy budget.

The estimate considers:

- Current battery state and health.
- Usable energy capacity.
- Payload and vehicle characteristics.
- Expected distance and altitude changes.
- Wind and environmental conditions.
- Takeoff, landing, and other mission-specific energy requirements.
- Energy-estimation uncertainty.
- Approved reserve requirements.

A route that fails the approved energy-feasibility policy must be rejected or replanned.

The planner may evaluate alternative routes, charging opportunities, or mission reassignment. Battery estimates must be revalidated against current authoritative vehicle state before execution.

## 10. Weather-Aware Routing

Weather-aware routing incorporates forecast and observed environmental conditions into route feasibility.

Relevant conditions may include:

- Wind speed and direction.
- Precipitation.
- Visibility.
- Temperature.
- Severe weather.
- Other vehicle-specific environmental limitations.

Weather data must retain source, timestamp, validity, and uncertainty metadata.

When weather data is stale, unavailable, or inconsistent, the planner must follow conservative operational policy. It must not silently assume favorable conditions.

Material weather changes may trigger route reassessment or local replanning.

## 11. Conflict-Aware Routing

Conflict-aware routing integrates with the Conflict Management domain.

The workflow includes:

1. Generate a candidate four-dimensional trajectory.
2. Retrieve relevant traffic and airspace state.
3. Submit the candidate to conflict evaluation.
4. Receive conflict assessments.
5. Evaluate possible mitigation alternatives.
6. Replan or reject infeasible candidates.
7. Re-evaluate the modified trajectory.
8. Submit the resulting candidate for deterministic safety validation.

Conflict detection and mitigation recommendations do not independently authorize route changes or command execution.

Emergency preemption and human takeover remain governed by their dedicated authoritative workflows.

## 12. Local Replanning

Replanning may be triggered by:

- New obstacles or environmental observations.
- Weather changes.
- Airspace restriction updates.
- Conflict detection.
- Drone performance degradation.
- Battery-state changes.
- Mission objective changes.
- Regional planning updates.

### 12.1 Replanning Workflow

1. Detect a material trigger.
2. Validate the freshness and provenance of the triggering data.
3. Reconstruct current drone and mission state.
4. Load the active route version.
5. Generate alternative short-horizon trajectories.
6. Evaluate geographic, temporal, energy, weather, and conflict constraints.
7. Submit feasible candidates for required safety and policy validation.
8. Obtain authorization for route activation.
9. Coordinate the activation with mission orchestration and command execution.
10. Verify the resulting execution state using trusted telemetry and command outcomes.

### 12.2 Replanning Failure

If no valid alternative exists, the system must follow the approved hold, contingency, escalation, or emergency workflow.

An unverified route change must not be treated as active.

## 13. Route Versioning and Lifecycle

Every route candidate is associated with an immutable version.

A new version is required when material route properties or planning assumptions change, including:

- Geometry.
- Altitude profile.
- Timing.
- Constraints.
- Environmental assumptions.
- Reservation references.
- Material planning inputs.

A conceptual lifecycle is:

`Draft → Evaluating → Validated → Ready for Activation → Active → Completed`

Additional outcomes include:

- Rejected.
- Suspended.
- Superseded.
- Indeterminate.
- Pending Reconciliation.

### 13.1 Version Metadata

Each version should capture:

| Field | Purpose |
|---|---|
| Route ID | Stable identity for the logical route. |
| Version ID | Unique immutable route version. |
| Mission ID | Associated mission. |
| Drone ID | Assigned drone, where applicable. |
| Parent Version ID | Previous version or source candidate. |
| Geometry | Four-dimensional trajectory representation. |
| Constraint Snapshot | Relevant constraints and policy references. |
| Input References | Versioned planning inputs. |
| Planning Algorithm Version | Planner implementation identifier. |
| Validation Results | Feasibility and safety evaluation references. |
| Reservation References | Related corridor or airspace reservations. |
| Created At | Version creation timestamp. |
| Created By | Service or authorized actor responsible for creation. |
| Lifecycle State | Current route-version state. |

### 13.2 Activation Controls

Before activation, the system must verify:

- The mission is in an appropriate state.
- The drone assignment is still valid.
- The route version is current and eligible.
- Required reservations remain valid.
- Relevant planning inputs have not become invalid.
- Deterministic safety validation has passed.
- Required policy and authorization checks have passed.
- Mission ownership and fencing information are valid.
- Command sequencing and execution state are consistent.

If activation outcome is uncertain, the system must reconcile authoritative mission, command, and telemetry state before attempting further action.

## 14. Regional Coordination

The platform supports multiple independent regional cells.

Regional planning must:

- Use the authoritative regional airspace and policy context.
- Preserve route and constraint provenance across regional boundaries.
- Coordinate boundary-crossing geometry and timing.
- Respect regional ownership and data-consistency boundaries.
- Avoid assuming that global state is transactionally consistent.
- Support controlled route reassessment when regional information changes.

Cross-region route planning must not assume a global database transaction or a single authoritative owner for all regional operational state.

## 15. Scalability and Performance

Route planning must support horizontal scaling across regional cells and planning workloads.

Key design considerations:

- Partition planning workloads by region and mission.
- Isolate long-running optimization jobs from latency-sensitive replanning.
- Apply bounded queues and admission control.
- Cache reusable static geographic and corridor information.
- Version dynamic airspace and weather inputs.
- Prevent stale cached state from becoming authoritative.
- Prioritize safety-critical operational workloads.
- Apply backpressure during regional degradation.
- Record planning latency and failure rates.

Performance targets must be defined and validated through workload modeling, simulation, and production measurements.

## 16. Reliability and Failure Handling

The route-planning subsystem must handle:

| Failure | Expected Handling |
|---|---|
| Global planner unavailable | Use approved fallback or hold new planning requests. |
| Regional planner unavailable | Do not assume regional feasibility; escalate or defer. |
| Weather source unavailable | Apply conservative policy based on data validity. |
| Airspace state stale | Reject or defer decisions requiring current state. |
| Conflict engine unavailable | Follow the approved conflict-check failure policy; do not bypass required checks. |
| Energy model unavailable | Reject or defer battery-dependent feasibility decisions. |
| Reservation unavailable | Evaluate alternatives or report infeasibility. |
| Telemetry delayed | Treat current vehicle state as uncertain where applicable. |
| Route activation uncertain | Reconcile before further activation or command actions. |
| Regional connectivity lost | Respect regional authority and approved degraded-operation policy. |

Retries must be bounded and idempotent where applicable. Physical commands must never be blindly replayed because a planning or activation request timed out.

## 17. Security and Governance

Route-planning operations must enforce:

- Service-to-service authentication.
- Role-based and attribute-based authorization.
- Regional data access boundaries.
- Input validation and schema versioning.
- Integrity protection for route versions.
- Audit records for planning and activation decisions.
- Protection of sensitive operational and location data.
- Controlled access to planning algorithms and configuration.
- Separation between advisory optimization and authoritative safety decisions.

AI-based planners may generate candidate routes or recommend alternatives. They must not bypass deterministic safety checks, policy evaluation, authorization, command signing, human takeover, or emergency preemption.

## 18. Observability

The subsystem should expose operational metrics such as:

| Metric | Description |
|---|---|
| `route_planning_requests_total` | Total route-planning requests. |
| `route_planning_duration_seconds` | End-to-end planning duration. |
| `route_planning_failures_total` | Failed planning requests. |
| `route_candidates_generated_total` | Candidate trajectories generated. |
| `route_validation_failures_total` | Failed route validation attempts. |
| `route_replanning_total` | Replanning operations. |
| `route_conflicts_detected_total` | Conflicts detected during evaluation. |
| `route_reservation_failures_total` | Failed reservation attempts. |
| `route_activation_rejections_total` | Rejected activation requests. |
| `route_data_staleness_seconds` | Age of relevant planning inputs. |

Logs and traces should capture:

- Mission and route identifiers.
- Route version and parent version.
- Planner and algorithm versions.
- Relevant input references.
- Planning and validation outcomes.
- Replanning triggers.
- Reservation references.
- Activation and reconciliation outcomes.

High-cardinality identifiers should remain in logs and traces rather than unrestricted metric labels.

## 19. Testing Strategy

### 19.1 Unit Testing

Test:

- Coordinate and altitude transformations.
- Trajectory interpolation.
- Time-window evaluation.
- Route-cost calculations.
- Energy estimation.
- Weather constraint evaluation.
- Route-version transitions.
- Candidate ranking and filtering.

### 19.2 Integration Testing

Validate interactions with:

- Mission Orchestrator.
- Fleet Management.
- Airspace Management.
- Conflict Engine.
- Weather services.
- Telemetry Platform.
- Safety Engine.
- Command Gateway.

### 19.3 Simulation Testing

Simulate:

- Dense traffic environments.
- Regional boundary crossings.
- Dynamic weather changes.
- Airspace restriction updates.
- Battery degradation.
- Drone capability differences.
- Communication loss.
- Delayed telemetry.
- Conflicting and stale planning inputs.

### 19.4 Failure and Recovery Testing

Verify:

- Planner service failures.
- Regional cell degradation.
- Reservation conflicts.
- Conflict engine unavailability.
- Route activation timeouts.
- Ownership lease expiration.
- Stale route-version activation attempts.
- Reconciliation of uncertain execution outcomes.

### 19.5 Safety Invariant Testing

The following invariants must always hold:

1. A route candidate is not flight authorization.
2. A corridor reservation is not flight authorization.
3. AI recommendations cannot bypass deterministic safety validation.
4. An active route cannot be replaced without the required activation workflow.
5. Stale or unknown state cannot be treated as evidence of safety.
6. Route versions remain immutable.
7. Uncertain physical command outcomes are reconciled rather than blindly replayed.
8. Human takeover and emergency preemption retain their authoritative precedence.

## 20. Related Documentation

| Document | Description |
|---|---|
| `four-dimensional-routing.md` | Four-dimensional trajectory representation and constraints. |
| `global-planning.md` | Global path generation and route selection. |
| `regional-planning.md` | Regional route refinement and boundary coordination. |
| `corridor-planning.md` | Corridor eligibility, capacity, and reservation workflows. |
| `local-planning.md` | Short-horizon planning and dynamic replanning. |
| `battery-aware-routing.md` | Energy estimation and battery-feasible routing. |
| `weather-aware-routing.md` | Environmental data and weather-aware constraints. |
| `conflict-aware-routing.md` | Conflict detection and route mitigation integration. |
| `route-versioning.md` | Immutable route versions and activation lifecycle. |

### Related Architecture Diagrams

- `diagrams/route-planning-architecture.mmd`
- `diagrams/four-dimensional-routing.mmd`
- `diagrams/global-planning-flow.mmd`
- `diagrams/regional-planning-flow.mmd`
- `diagrams/corridor-planning.mmd`
- `diagrams/local-replanning.mmd`
- `diagrams/battery-aware-routing.mmd`
- `diagrams/weather-aware-routing.mmd`
- `diagrams/conflict-aware-routing.mmd`
- `diagrams/route-versioning-lifecycle.mmd`

## 21. Design Principles

The route-planning subsystem follows these principles:

- Hierarchical planning with clear global and regional responsibilities.
- Four-dimensional trajectory representation.
- Explicit handling of uncertainty and data freshness.
- Separation of route feasibility, reservation, authorization, and execution.
- Immutable route versions and traceable planning decisions.
- Deterministic safety validation independent of optimization.
- Controlled replanning with mission-state reconciliation.
- Regional authority and failure isolation.
- AI-assisted optimization under deterministic safety controls.
- Continuous verification through telemetry and simulation.
