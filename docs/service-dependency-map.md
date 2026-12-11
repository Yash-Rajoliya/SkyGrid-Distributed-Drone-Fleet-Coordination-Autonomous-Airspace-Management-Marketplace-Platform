
# Service Dependency Map

## 1. Purpose

This document describes the intended dependency relationships between platform services. The map is logical; exact network topology, protocols, and deployment boundaries must be specified in service-level contracts.

## 2. Dependency principles

- Keep synchronous dependencies out of latency-sensitive paths unless they are necessary for correctness.
- Make safety and authorization dependencies explicit.
- Prefer asynchronous events for non-blocking notifications, projections, analytics, and historical processing.
- Define timeouts and failure behavior for every remote call.
- Prevent cyclic ownership dependencies.
- Avoid direct cross-service database writes.
- Do not allow optional AI, analytics, or notification services to bypass or weaken safety controls.

## 3. Logical dependency diagram

```mermaid
flowchart TD
    UI[Operator and Fleet Interfaces] --> GW[API Gateway]
    GW --> ID[Identity and Authorization]
    GW --> FLEET[Fleet Service]
    GW --> PILOT[Pilot Service]
    GW --> AIR[Airspace Service]
    GW --> MARKET[Marketplace Service]
    GW --> MISSION[Mission Orchestrator]

    MARKET --> AIR
    MISSION --> FLEET
    MISSION --> PILOT
    MISSION --> AIR
    MISSION --> PLAN[Planning Engine]
    PLAN --> CONFLICT[Conflict Engine]
    MISSION --> SAFETY[Safety Engine]
    PLAN --> SAFETY
    SAFETY --> COMMAND[Command Service]
    COMMAND --> DRONE[Drone Connectivity]

    DRONE --> TG[Telemetry Gateway]
    TG --> KAFKA[Kafka Event Streams]
    KAFKA --> TP[Telemetry Processor]
    KAFKA --> AUDIT[Audit Pipeline]
    KAFKA --> NOTIFY[Notification Service]

    FLEET --> KAFKA
    PILOT --> KAFKA
    AIR --> KAFKA
    MARKET --> KAFKA
    MISSION --> KAFKA
    COMMAND --> KAFKA

    PG[(PostgreSQL / PostGIS)] --- FLEET
    PG --- PILOT
    PG --- AIR
    PG --- MARKET
    PG --- MISSION
    REDIS[(Redis: Ephemeral State)] --- MISSION
    S3[(S3: Historical Objects)] --- TP
    OS[(OpenSearch: Derived Search)] --- TP
```

The diagram shows logical relationships, not a mandatory direct connection from every service to every technology. A service should use only the stores and integrations required by its ownership domain.

## 4. Dependency classes

### Synchronous dependencies

Examples include authorization checks, current eligibility checks, reservation validation, mission state transitions, and safety evaluation. Each must have an explicit timeout, failure policy, and consistency requirement.

If a required safety or authorization dependency is unavailable, the affected command path must not proceed as if validation had succeeded.

### Asynchronous dependencies

Examples include audit event delivery, notifications, historical telemetry processing, analytical indexing, and non-critical projections.

These flows require durable event contracts, retry handling, duplicate tolerance, dead-letter handling, and lag monitoring.

### External dependencies

Examples include identity providers, payment providers, weather data, airspace restriction feeds, and drone communication networks.

External data must carry source, freshness, validity, and error information appropriate to its use. Stale or unavailable data must trigger the documented degraded-mode policy.

## 5. Cycle control

A synchronous dependency cycle can create deadlocks, cascading latency, and ambiguous ownership. Before adding an edge, determine whether it should be:
- A synchronous query.
- A domain command.
- An asynchronous event.
- A replicated read model.
- An explicit workflow step.

Cross-service workflows should generally be coordinated by an identified orchestrator rather than distributed across hidden callbacks.

## 6. Failure propagation

Every dependency edge must define:
- Connection and request timeout.
- Retry eligibility and maximum attempts.
- Circuit-breaker or equivalent isolation behavior where appropriate.
- Fallback or safe-stop behavior.
- Metrics and alerts.
- Recovery and reconciliation behavior.

## 7. Review rule

Any new dependency must be reflected in this map and reviewed for latency, security, regional locality, failure propagation, and ownership impact. A service must not gain direct write access to another service's authoritative datastore as a shortcut.
