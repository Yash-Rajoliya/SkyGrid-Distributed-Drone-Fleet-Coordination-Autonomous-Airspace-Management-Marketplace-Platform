
# Service Dependency Map

## 1. Purpose

This document records the principal logical dependencies between platform components and the rules governing those dependencies.

The diagram is conceptual; exact protocols, endpoints, and deployed topology belong in service contracts and infrastructure documentation.

## 2. Logical Dependency Map

```mermaid
flowchart TD
    UI["Web and External Clients"] --> GW["API Gateway"]
    GW --> ID["Identity"]
    GW --> FLEET["Fleet"]
    GW --> PILOT["Pilot"]
    GW --> AIR["Airspace"]
    GW --> MARKET["Marketplace"]
    GW --> MISSION["Mission Orchestrator"]

    MARKET --> AIR
    MISSION --> FLEET
    MISSION --> PILOT
    MISSION --> AIR
    MISSION --> PLAN["Planning Engine"]
    PLAN --> CONFLICT["Conflict Engine"]
    MISSION --> SAFETY["Safety Engine"]
    PLAN --> SAFETY
    SAFETY --> CMD["Command Service"]
    CMD --> DRONE["Drone Connectivity"]

    DRONE --> TG["Telemetry Gateway"]
    TG --> KAFKA["Kafka"]
    KAFKA --> TP["Telemetry Processor"]
    KAFKA --> AUDIT["Audit"]
    KAFKA --> NOTIFY["Notification"]

    FLEET --> KAFKA
    PILOT --> KAFKA
    AIR --> KAFKA
    MARKET --> KAFKA
    MISSION --> KAFKA
    CMD --> KAFKA
```

## 3. Dependency Rules

- A dependency must have a documented purpose and owner.
- Synchronous dependencies must define deadlines and failure behavior.
- Optional asynchronous consumers must not block unrelated state changes without a documented requirement.
- Critical safety and authorization dependencies must fail according to their safety policy.
- Cyclic synchronous dependencies should be eliminated.
- Cross-service database writes are prohibited unless a specific approved protocol defines ownership and consistency.
- Global services should not become unnecessary dependencies for regional operational hot paths.

## 4. Dependency Classification

For every edge, record:
- Interaction type: synchronous API, RPC, event, or data projection.
- Required or optional status.
- Latency and availability expectations.
- Authentication and authorization.
- Timeout and retry policy.
- Data freshness requirements.
- Regional locality.
- Failure propagation.
- Recovery and reconciliation.

## 5. Review Procedure

Before adding a dependency, determine whether the need can be met through an existing contract or derived read model. Evaluate added latency, failure coupling, security scope, operational burden, and test requirements.

## 6. Acceptance

The dependency map is current when each production service's required dependencies and critical failure paths are documented and consistent with implemented contracts.
