# Drone Fleet Coordination Simulator

A deterministic, configurable simulation toolkit for exercising drone fleet
coordination, mission orchestration, telemetry ingestion, safety validation,
and regional platform behavior.

## Components

| Component | Responsibility |
|---|---|
| `drone-simulator` | Simulate drone motion, battery, sensors, communication, and failures |
| `fleet-generator` | Generate reproducible fleets from drone profiles and distributions |
| `mission-generator` | Generate mission workloads and operational stress scenarios |

## Requirements

- Python 3.11+
- No third-party dependencies for the current implementation

Run each component from the repository root:

```bash
python -m simulator.drone_simulator.main --steps 10
python -m simulator.fleet_generator.main --count 100 --seed 42
python -m simulator.mission_generator.main --count 50 --seed 42

The commands above use Python package-style module paths. Add an empty
__init__.py to each package directory if your runtime requires explicit
packages, or invoke the scripts directly from their respective directories.
Simulation safety boundary
This simulator is for offline software testing and controlled simulation only.
It does not provide real-world flight authorization, certified flight dynamics,
regulatory approval, or a safety case for an actual aircraft.

Simulation output must not be treated as evidence that a physical flight is safe.
Any real-world command path must independently enforce authorization,
geofencing, airspace separation, battery reserves, command expiry, fencing
tokens, human takeover, and emergency preemption.
Reproducibility
Always record:
- simulator version or Git commit;
- random seed;
- fleet profile configuration;
- scenario name and parameters;
- simulation step size and duration;
- generated dataset identifier.
Use fixed seeds in automated tests. Use multiple seeds in performance and
robustness experiments.
Extension points
- Publish generated telemetry to a local Kafka test cluster.
- Persist scenario metadata and output manifests to object storage.
- Add route/airspace geometry validation and deterministic replay.
- Add regional partitions, shard ownership, leases, and failover scenarios.
- Add benchmark harnesses for ingestion throughput and mission scheduling.
These integrations are not enabled by the base implementation.
