
# ADR-001: AWS as the Primary Cloud

- **Status:** Accepted
- **Decision type:** Infrastructure
- **Scope:** Primary hosting and managed platform services

## Context

The platform requires a cloud foundation for regional service deployment, durable data, event streaming, object storage, identity integration, observability, key management, and disaster recovery.

Drone coordination also requires clear regional boundaries. A cloud choice must support isolated regional deployments and controlled expansion without making global connectivity a prerequisite for every regional mission decision.

## Decision

Use AWS as the primary cloud platform.

The baseline deployment may use:

- Amazon EKS for Kubernetes workloads.
- Amazon RDS for PostgreSQL where its operational constraints meet requirements, with PostGIS support verified for the selected engine and version.
- Amazon S3 for historical data, archives, and approved backup artifacts.
- AWS-managed or self-managed Kafka-compatible infrastructure, selected through capacity, durability, latency, and operational evaluation.
- AWS networking, IAM, KMS, secrets management, monitoring, and audit services.
- Infrastructure as code for repeatable environment provisioning.

The exact service selection and topology remain subject to cost, regional availability, security, workload testing, and operational approval.

## Alternatives Considered

1. **Multi-cloud from day one:** Increases portability options but adds identity, networking, observability, and operational complexity before the platform's deployment model is validated.
2. **Self-managed infrastructure on generic virtual machines:** Offers control but increases maintenance burden for orchestration, upgrades, recovery, and scaling.
3. **Another single-cloud provider:** Potentially viable, but would require a separate capability and cost evaluation.

## Consequences

### Positive

- A coherent foundation for managed infrastructure and regional deployments.
- Access to cloud-native identity, key management, networking, storage, and operational tooling.
- Infrastructure can be provisioned through reviewed, version-controlled code.

### Negative and Risks

- Provider-specific services can increase lock-in.
- Regional service availability and quotas may constrain deployment.
- Managed services do not remove the need for backups, restore tests, security reviews, or failure handling.
- Cloud region boundaries alone do not guarantee data sovereignty or regulatory compliance.

## Security and Safety

- Separate environments and permissions using least privilege.
- Protect command-signing keys using approved key-management controls.
- Restrict and audit production changes.
- Keep safety enforcement inside the platform's trusted command path rather than depending on cloud availability alone.
- Evaluate data residency, retention, and cross-region transfer requirements before enabling replication.

## Validation Criteria

- Required services are available in intended deployment regions.
- Infrastructure can be reproduced from reviewed code.
- Recovery procedures are tested against documented RTO/RPO objectives.
- Security, cost, capacity, and regional-dependency reviews are completed before production use.

## Review Triggers

Reconsider this ADR if cloud-region constraints, cost, regulatory requirements, availability objectives, or provider dependency materially change.

## Related Decisions

- ADR-007: Kubernetes for Orchestration
- ADR-008: Regional-Cell Architecture
- ADR-012: Single-Region-First Rollout
