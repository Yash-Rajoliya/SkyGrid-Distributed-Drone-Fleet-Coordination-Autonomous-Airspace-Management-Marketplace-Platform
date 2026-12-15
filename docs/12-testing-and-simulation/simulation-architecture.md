# Simulation Architecture

## 1. Purpose

Define the architecture for reproducible simulation of drones, fleets, airspace, missions, environmental conditions and platform failures.

## 2. Components

- **Scenario manager:** loads versioned scenarios and execution parameters.
- **Clock service:** supports controlled simulation time where appropriate.
- **Drone simulator:** models movement, battery, sensors, communication and actuator state at the required fidelity.
- **Fleet simulator:** coordinates many simulated vehicles and fleet events.
- **Airspace simulator:** models zones, corridors, capacity, restrictions and temporal changes.
- **Environment model:** supplies weather, visibility, wind and other relevant conditions.
- **Platform under test:** real application services connected through isolated interfaces.
- **Event recorder:** records inputs, outputs, timestamps, seeds and state transitions.
- **Assertion engine:** checks safety properties, expected workflows and invariants.
- **Results store:** persists scenario reports, failures and replay artifacts.

## 3. Simulation Time

Distinguish wall-clock time, simulation time, source event time and processing time. Define how timers, expiries, leases and event ordering behave when simulation time advances faster or slower than wall-clock time.

Never allow accelerated simulation time to create ambiguity in production command expiry or authorization.

## 4. Fidelity Levels

Choose model fidelity based on the question being tested. A lightweight kinematic simulator may be sufficient for scheduling but inadequate for controller dynamics, radio interference or sensor error.

Document simplifications and unsupported phenomena.

## 5. Isolation

Use synthetic identities, isolated topics and databases, test-only credentials and explicit environment markers. Block accidental access to live command endpoints.

## 6. Reproducibility

Record scenario version, simulator version, random seed, initial state, event schedule, model parameters and platform revision.

## 7. Safety Assertions

Check geofence compliance, separation policy, command expiry, mode-transition rules, emergency precedence and reconciliation behavior. The simulator must not share the same untested implementation as the system under test for every oracle; use independent oracles or cross-checks where practical.

## 8. Limitations

Simulation is evidence for modeled conditions only. It cannot fully reproduce all physical, environmental, regulatory or human factors. Hardware and controlled operational validation remain separate gates.