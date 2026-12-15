# Infrastructure and Deployment

## Purpose

This directory documents the infrastructure architecture, deployment topology, release mechanisms and operational safeguards required to run the Drone Fleet Coordination & Airspace Marketplace.

## Scope

- AWS cloud architecture and Kubernetes/EKS deployment.
- Regional-cell isolation and service placement.
- Networking, ingress, service communication and connectivity.
- Infrastructure as code and environment management.
- Configuration, secret distribution and container builds.
- CI/CD, release management, canary and blue-green deployment.
- Rollback, schema evolution and database migration safety.

## Architectural Principles

1. Regional cells own their operational data and mission execution responsibilities.
2. Infrastructure is reproducible, version-controlled and reviewed.
3. Workload identity and least-privilege access are preferred over long-lived credentials.
4. Deployment health is distinct from application readiness and safety readiness.
5. Releases are staged, observable and reversible where technically possible.
6. Database migrations use an explicit compatibility and recovery strategy.
7. Safety controls and authorization boundaries remain enforced throughout deployment.
8. A regional or service rollback must not create competing mission owners or replay physical commands.

## Technology Context

The target platform uses AWS, EKS, containerized Go and Python services, React/TypeScript applications, PostgreSQL/PostGIS, Kafka, Redis, S3 and OpenSearch. Terraform is the preferred infrastructure-as-code baseline; other tooling requires an explicit architecture decision.

## Required Evidence

Each deployable service should have a versioned build definition, deployment manifest or chart, resource and health configuration, security requirements, dependency declarations, rollout policy, observability configuration and rollback or recovery instructions.

Infrastructure changes should include a plan review, validation, ownership, environment scope and post-deployment verification.

## Related Documents

See the infrastructure architecture, cloud architecture, Kubernetes architecture, regional-cell deployment, networking, infrastructure-as-code, environment and configuration management, secrets, container builds, CI/CD, release management, canary deployment, blue-green deployment, rollback strategy and database migration documents.