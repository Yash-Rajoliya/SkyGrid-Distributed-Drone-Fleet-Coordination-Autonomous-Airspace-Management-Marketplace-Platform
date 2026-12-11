
# Glossary

| Term | Definition |
|---|---|
| API | A published interface through which software components exchange requests and responses |
| Airspace capacity | The permitted amount of operational use within a defined airspace scope and time interval |
| Airspace restriction | A rule or condition limiting operations within a spatial, temporal, altitude, or jurisdictional scope |
| Audit record | A retained record of a significant action, decision, or security-relevant event |
| Authorization | The determination that an identity or workflow is permitted to perform an operation |
| Autonomy policy | Versioned rules governing which autonomous actions are permitted under specified conditions |
| Backpressure | A mechanism that limits upstream work when downstream processing cannot keep up |
| Cell | A bounded deployment and operational ownership unit |
| Command | An instruction intended to cause an action in a target system |
| Command expiry | A deadline after which a command must no longer be accepted for execution |
| Command integrity | Protection that allows a receiver to detect unauthorized modification or forgery of a command |
| Command sequence | Ordering metadata used to reject stale or invalidly ordered commands |
| Conflict assessment | A record describing a potential incompatibility between routes, operations, or reservations |
| Control plane | The coordination and management portion of a distributed platform |
| Data plane | The portion handling operational requests, data flow, or execution traffic |
| Dead-letter queue | A controlled destination for messages that normal processing cannot complete |
| Derived data | Data calculated or projected from an authoritative source |
| Drone | An unmanned aircraft or drone platform represented by the system |
| Event | A record of a domain occurrence that has happened |
| Event envelope | Common metadata surrounding a versioned event payload |
| Eventual consistency | A consistency model in which replicas or projections may temporarily differ before converging |
| Fencing token | A value used to reject operations from an owner whose authority is stale |
| Fleet | A managed collection of drones and associated operational resources |
| Fully autonomous mode | An operating mode without continuous human input for every decision, bounded by applicable policies and safety controls |
| Human takeover | An authorized workflow to transfer or prioritize control to a human |
| Idempotency key | A stable identifier used to recognize retries of the same logical operation |
| Mission | An operation with goals, constraints, resources, and a defined lifecycle |
| Mission owner | The component currently authorized to commit authoritative mission updates |
| Mission reconciliation | Recovery logic that compares mission state with available execution evidence |
| Outbox pattern | A persistence pattern that links state changes to reliably publishable events |
| Pilot | A human operator whose identity, qualifications, and assignment may be validated |
| PostGIS | A PostgreSQL extension providing spatial data types and operations |
| Regional failover | Transfer of eligible workload or ownership following a regional failure |
| Reservation | A time- or resource-bounded commitment whose exact semantics depend on its domain |
| Route plan | A versioned candidate or approved path for mission execution |
| Safety gate | A mandatory check that must pass before a covered action may proceed |
| Safety engine | A component responsible for evaluating defined safety constraints |
| Saga | A workflow pattern that coordinates multiple local transactions with explicit recovery or compensation |
| SLO | A service-level objective defining a target for a measured service indicator |
| System of record | The authoritative owner for a defined set of persistent data |
| Tenant | An organizational or customer boundary used to scope data and permissions |
| Telemetry | Time-associated observations about a drone, service, or operational environment |
| Trace context | Identifiers used to correlate work across distributed components |
| Workload profile | A description of traffic volume, request mix, concurrency, payloads, and temporal patterns |
| Zero-trust boundary | A boundary where identity, authorization, and input validity are verified rather than assumed |

## Usage Note

This glossary provides common definitions. Where a domain document defines a more precise state or protocol meaning, that domain-specific definition governs its implementation contract. Changes to canonical terminology should be reflected in this glossary and relevant APIs, events, and diagrams.
