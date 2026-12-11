
# Physical Architecture

## 1. Purpose

This document describes the intended deployment topology for the reference architecture. It identifies infrastructure boundaries and deployment responsibilities without asserting that the infrastructure has already been provisioned.

## 2. Reference Deployment

The baseline targets AWS with Kubernetes-based application workloads. Terraform manages infrastructure definitions, while controlled delivery pipelines deploy versioned application artifacts and configuration.

A deployment may contain:
- Global coordination workloads.
- One or more regional cells.
- Regional Kubernetes clusters or separately isolated workload environments.
- Regional data stores and event infrastructure.
- Shared or regional observability components.
- External integration endpoints.
- Controlled administrative and deployment access.

The exact AWS services, network ranges, cluster count, and account topology must be defined in deployment-specific infrastructure documents.

## 3. Network Boundaries

Network architecture must separate:
- Public ingress.
- Authenticated application traffic.
- Internal service-to-service communication.
- Database and broker access.
- Administrative access.
- External-provider connectivity.
- Telemetry and observability transport.

Use private networking and least-privilege rules for internal data services wherever supported by the deployment model. Public exposure of a component requires an explicit security justification.

## 4. Workload Placement

Place workloads according to latency, ownership, resource profile, and failure-isolation requirements.

- API workloads should scale according to request volume and concurrency.
- Planning workloads need bounded CPU, memory, and execution budgets.
- Telemetry consumers should scale according to partition availability and measured lag.
- Safety and command workloads require reviewed resource and failure policies.
- Historical analytics should avoid starving latency-sensitive control paths.
- Administrative and global coordination workloads should not become unnecessary dependencies for regional execution.

## 5. Data Placement

Each authoritative data store must have an identified domain owner and region/cell scope.

- PostgreSQL/PostGIS stores assigned transactional and spatial state.
- Kafka stores events within configured retention and replication guarantees.
- Redis holds explicitly classified ephemeral or cached state.
- S3 stores historical objects and replay artifacts.
- OpenSearch stores derived search and analytical projections.

Data replication across regions must specify whether the copy is authoritative, read-only, or reconstructable.

## 6. Deployment and Release

The physical deployment must support:
- Versioned artifacts and controlled configuration.
- Health-checked rollout.
- Graceful shutdown.
- Database migration coordination.
- Rollback or forward-recovery planning.
- Secrets management.
- Resource requests and limits.
- Network policy and workload identity.
- Observability and release verification.

## 7. Resilience

Node, workload, availability-zone, cell, and regional failure are different scenarios and require separate recovery expectations.

A multi-zone cluster does not by itself establish regional disaster recovery. Regional recovery must account for data replication, mission ownership, command uncertainty, and external physical state.

## 8. Infrastructure Security

Infrastructure changes must be reviewed, version-controlled, and applied through authorized automation. Production privileges should be separated from ordinary development permissions. Secrets and signing keys must not be embedded in Terraform source or container images.

## 9. Physical Architecture Evidence

Before production acceptance, record the actual deployed topology, network boundaries, cluster configuration, data placement, scaling policies, recovery procedures, and measured capacity. The reference topology is a design baseline, not deployment evidence.
