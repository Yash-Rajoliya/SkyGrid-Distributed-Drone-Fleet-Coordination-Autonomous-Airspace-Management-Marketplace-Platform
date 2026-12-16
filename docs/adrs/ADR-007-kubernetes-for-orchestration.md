
# ADR-007: Kubernetes for Workload Orchestration

- **Status:** Accepted
- **Decision type:** Runtime and deployment

## Context

The platform comprises independently deployable services with different scaling profiles, including APIs, event consumers, planning workloads, telemetry processors, and background workflows. It requires repeatable deployments, health checks, resource limits, and controlled rollout procedures.

## Decision

Use Kubernetes, with Amazon EKS as the baseline managed deployment option, to orchestrate containerized platform workloads.

Use declarative manifests or Helm/Kustomize-style packaging, reviewed infrastructure and deployment code, readiness and liveness probes, resource requests and limits, workload identity, network policies where supported, and progressive release strategies.

Use horizontal scaling based on validated workload signals. Safety-sensitive services must define behavior under overload and dependency loss; scaling alone is not a safety control.

## Alternatives Considered

1. **Virtual machines with manual orchestration:** Viable for some workloads but increases deployment and lifecycle management effort.
2. **Serverless for every service:** Useful for event-driven and bursty tasks but may not suit every long-running, stateful, or latency-sensitive service.
3. **Self-managed Kubernetes:** Provides control but transfers more cluster operations and upgrades to the platform team.

## Consequences

### Positive

- Standardized deployment and workload lifecycle.
- Supports controlled rollout, rollback, health probes, and horizontal scaling.
- Enables consistent configuration and service packaging.

### Negative and Risks

- Cluster operations, networking, scheduling, upgrades, and resource isolation remain complex.
- Incorrect probes can trigger cascading restarts.
- Autoscaling can lag sudden load changes and does not solve queue or database bottlenecks.
- Cluster availability does not establish the correctness of mission or command state.

## Safety and Operations

- Keep mission ownership and durable state in appropriate data stores.
- Use graceful shutdown and consumer rebalance procedures.
- Drain or terminate workers without abandoning command reconciliation.
- Separate workload identities and restrict network and secret access.
- Do not deploy policy or model changes in a way that silently bypasses runtime validation.

## Validation Criteria

- Rollout, rollback, node failure, and capacity exhaustion are tested.
- Probes reflect real readiness, not merely process existence.
- Workload resource limits and scaling signals are benchmarked.
- Stateful dependencies have separate backup and recovery plans.

## Review Triggers

Reassess if deployment scale, operational complexity, workload types, or service availability requirements change.

## Related Decisions

- ADR-001: AWS as Primary Cloud
- ADR-008: Regional-Cell Architecture
