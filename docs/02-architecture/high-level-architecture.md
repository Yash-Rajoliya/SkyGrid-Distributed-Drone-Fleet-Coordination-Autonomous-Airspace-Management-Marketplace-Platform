
# High-Level Architecture

## 1. Purpose

This document describes the major architectural layers and the relationships between user interfaces, global coordination, regional cells, domain services, safety-sensitive execution, and data infrastructure.

## 2. Architecture Summary

The platform follows a domain-oriented service architecture with regional operational cells and a limited global coordination layer.

The design separates:
- User-facing interfaces from domain authority.
- Global coordination from regional execution.
- Transactional records from caches and derived projections.
- Decision proposals from safety authorization and command execution.
- Synchronous operations from asynchronous processing.
- Physical command delivery from verified mission outcomes.

## 3. Major Layers

### 3.1 Experience layer
React and TypeScript interfaces support fleet administration, mission dispatch, marketplace activity, operations dashboards, and authorized control workflows.

The frontend presents state and submits requests; it is not the source of operational authorization.

### 3.2 API and identity layer
The API gateway provides request routing, authentication integration, rate controls, and correlation. Owning services enforce operation-specific authorization.

### 3.3 Global coordination layer
Global capabilities manage appropriate cross-region identity integration, policy distribution, fleet-wide visibility, and regional coordination. Global synchronous calls should be avoided on regional operational hot paths unless required.

### 3.4 Regional cell layer
Each cell hosts the services and data needed for its assigned operational scope. Cell boundaries define data ownership, capacity, routing, and failure-isolation expectations.

### 3.5 Domain services
Fleet, pilot, airspace, marketplace, mission orchestration, planning, conflict, safety, command, telemetry, notification, and audit responsibilities are separated by domain ownership.

### 3.6 Event and data layer
Kafka supports durable asynchronous event transport. PostgreSQL/PostGIS provides transactional and spatial storage for assigned domains. Redis supports cache and ephemeral state. S3 stores historical objects, while OpenSearch serves derived search and analytical projections.

### 3.7 Platform and observability layer
Kubernetes, Terraform, OpenTelemetry, Prometheus, Grafana, Loki, and Tempo support deployment, infrastructure management, monitoring, and troubleshooting.

## 4. Critical Operational Path

The conceptual execution path is:

`Mission Context → Plan Proposal → Constraint and Conflict Evaluation → Safety Validation → Authorization → Command Integrity Protection → Delivery → Outcome Verification → Mission Reconciliation`

The exact sequence and checks depend on the command class and operating mode. Mandatory safety and authorization controls must remain enforced.

## 5. Data Ownership

Each domain service owns its authoritative writes. Other services interact through published APIs and events or use explicitly derived read models.

The architecture does not assume that PostgreSQL, Redis, Kafka, S3, and OpenSearch hold interchangeable versions of the same authority.

## 6. Regional Fault Isolation

Regional cells should continue independent operations when their required local dependencies remain healthy. A global service outage must not unnecessarily disable regional functions that do not require that service.

Cross-region mission movement requires explicit ownership transfer, fencing, and reconciliation. It is not an automatic consequence of service discovery or load balancing.

## 7. Technology Mapping

| Concern | Baseline technology |
|---|---|
| Core backend | Go |
| AI and optimization | Python |
| Web interface | React and TypeScript |
| Transactional and spatial state | PostgreSQL and PostGIS |
| Event transport | Kafka |
| Cache and ephemeral state | Redis |
| Historical objects | S3 |
| Search and analytics | OpenSearch |
| Orchestration | Kubernetes |
| Infrastructure as code | Terraform |
| Observability | OpenTelemetry, Prometheus, Grafana, Loki, Tempo |

## 8. Evolution Strategy

Begin with a limited, verifiable deployment scope. Add independent services, regional cells, partitioning, and advanced autonomy as demonstrated workload and ownership requirements justify them.

The architecture is considered validated only to the extent supported by implementation, integration tests, operational exercises, and benchmark evidence.
