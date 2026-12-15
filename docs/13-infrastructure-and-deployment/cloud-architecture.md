# Cloud Architecture

## 1. Purpose

Describe the intended AWS foundation for compute, networking, data, identity and operational tooling.

## 2. Cloud Resource Domains

- **Network:** VPCs, subnets, routing, private connectivity, controlled egress and ingress.
- **Compute:** EKS node groups, Kubernetes workloads and approved auxiliary compute.
- **Data:** PostgreSQL/PostGIS, Kafka infrastructure, Redis, S3 and OpenSearch.
- **Identity:** IAM roles, workload identity, administrative access and service permissions.
- **Security:** KMS-backed encryption, security groups, network policies, audit logs and image scanning.
- **Observability:** metrics, logs, traces, alerting and cloud-provider audit records.
- **Delivery:** Terraform state, build artifacts, image registry and release automation.

The exact AWS managed-service choices and regional availability must be verified against current requirements, service quotas and the approved cloud design.

## 3. Account and Environment Separation

Separate production from nonproduction using distinct accounts or equivalent enforced isolation. Apply organization-level controls where available. Limit production write access and require audited, role-based access for privileged changes.

## 4. Regional Strategy

Choose deployment regions based on jurisdiction, latency, availability, data residency and disaster recovery requirements. A regional cell should have explicit ownership of operational state and dependencies.

A second region is not automatically a safe failover target: it needs compatible configuration, current durable data, capacity, tested ownership transfer and an approved recovery procedure.

## 5. Resilience

Design around independent failure domains. Distribute stateless replicas across appropriate zones, test database and broker failure behavior, and document what happens when a dependency is unavailable.

Do not claim a cloud-provider availability characteristic as an application-level guarantee without end-to-end evidence.

## 6. Cost and Quotas

Track resource utilization, storage growth, data transfer, managed-service costs and quota consumption. Review quotas before capacity increases or regional expansion.

## 7. Security Baseline

Require encryption, least privilege, audit logging, protected deployment identities, approved network paths and managed key rotation. Never place credentials in images, source code or plain deployment manifests.

## 8. Validation

Cloud architecture changes require a reviewed Terraform plan, security validation, connectivity checks, service health checks and verification of backup and recovery assumptions where relevant.