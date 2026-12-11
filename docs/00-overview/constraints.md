
# Constraints

## 1. Purpose

This document identifies constraints that influence architecture, implementation, deployment, and operational acceptance. Constraints may originate from safety, security, domain behavior, technology decisions, organizational needs, or external systems.

## 2. Safety Constraints

- Mandatory safety validation cannot be bypassed by AI-generated proposals or optimization results.
- Command authorization and integrity controls must apply before eligible commands are executed.
- Emergency preemption and authorized human takeover must have explicit priority rules.
- Loss of required safety information must trigger the documented safe behavior.
- Stale or unverified information must not be silently treated as current.
- The platform must not claim that a software-only design guarantees physical safety in all environments.

## 3. Distributed-Systems Constraints

- A service must not directly write another service's authoritative database tables.
- Cross-service workflows cannot assume a single atomic transaction.
- Event delivery may be duplicated and delayed; consumers must handle these conditions.
- Network partitions can prevent reliable coordination between regions.
- Mission ownership must protect against stale owners and split-brain execution.
- Recovery must reconcile physical and external outcomes before repeating consequential actions.

## 4. Data Constraints

- PostgreSQL is the principal transactional system of record for the domains assigned to it.
- PostGIS supports spatial representation and queries, subject to defined coordinate and altitude conventions.
- Redis data must be classified as cache or ephemeral state unless a specific reviewed design establishes otherwise.
- Kafka events are not automatically the authoritative current state of every domain entity.
- S3 historical records and OpenSearch indexes serve distinct purposes and must have explicit retention and rebuild policies.
- Derived projections must identify their freshness and recovery strategy when stale data affects decisions.

## 5. Security Constraints

- All protected operations require server-side authentication and authorization.
- Tenant identifiers and resource IDs supplied by clients must not be trusted as proof of access rights.
- Secrets and private keys must not be committed to source control or exposed in logs.
- Privileged changes require appropriate access control and auditability.
- External inputs, events, model outputs, and device messages must be validated at trust boundaries.

## 6. Technology Constraints

The reference architecture assumes:
- AWS as the primary initial cloud.
- Kubernetes for workload orchestration.
- Go for core backend services.
- Python for AI and optimization workloads.
- React/TypeScript for web applications.
- PostgreSQL/PostGIS, Kafka, Redis, S3, and OpenSearch for their defined data and processing roles.
- Terraform for infrastructure as code.

These choices are baseline decisions rather than a prohibition on future change. Any alternative must be evaluated for operational burden, migration cost, performance, reliability, security, and consistency with existing contracts.

## 7. External-System Constraints

- Drone connectivity and supported commands depend on the device and protocol integration.
- Payment operations depend on provider contracts and may require reconciliation after timeouts.
- Weather and airspace feeds may be incomplete, delayed, or temporarily unavailable.
- Identity and certification assertions require validation against configured trust sources.
- Regulatory obligations depend on the actual jurisdiction, operation, and deployment.

## 8. Scale and Cost Constraints

High-scale targets must be supported by measured workload models rather than architectural diagrams alone. Regional scaling, partitioning, replication, and independent service scaling introduce costs and operational responsibilities.

The design should not require every future scale target to be reached by the first release. Initial deployments should use measurable milestones and evolve based on bottleneck evidence.

## 9. Documentation and Implementation Constraints

- Documentation filenames and domain ownership must remain consistent across batches.
- API and event examples are illustrative until formal schemas are published.
- Proposed components must not be described as deployed or production-proven without evidence.
- Safety, security, recovery, and performance claims must be traceable to verification artifacts.

## 10. Constraint Review

Revisit these constraints when the cloud provider, target jurisdictions, drone protocols, autonomy policy, deployment topology, or required workload envelope changes materially.
