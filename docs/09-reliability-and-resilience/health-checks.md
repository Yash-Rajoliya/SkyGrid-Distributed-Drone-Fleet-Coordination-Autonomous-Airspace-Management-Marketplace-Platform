# Health Checks

## 1. Purpose

Health checks expose the operational condition of a service to orchestration systems, load balancers, monitoring, and operators.

Health checks are signals, not proof that the complete mission workflow is safe or correct.

## 2. Check types

- **Process health:** the process is running and its event loop or runtime is responsive.
- **Liveness:** the process can continue operating without a restart.
- **Readiness:** the instance can safely accept its intended class of traffic.
- **Dependency health:** required dependencies meet defined health criteria.
- **Operational health:** the service can perform its domain responsibilities within approved constraints.
- **Safety readiness:** required safety evidence and enforcement components are available for a specific operation.

Do not collapse these signals into one ambiguous `healthy` Boolean.

## 3. Implementation guidance

Health endpoints should be fast, bounded, and inexpensive. Avoid deep dependency fan-out on every probe. Use cached dependency observations with timestamps where appropriate, while making staleness explicit.

A dependency outage should not automatically trigger endless restarts of every service that depends on it. Readiness can be withdrawn when necessary without treating every dependency failure as a process crash.

## 4. Regional and cell health

Cell health should include ownership status, durable storage availability, event-processing lag, mission reconciliation backlog, and critical control-path readiness. A cell must not claim operational readiness merely because its containers are running.

## 5. Security

Restrict detailed health information to authorized audiences. Public endpoints should reveal only what is required to route traffic safely.

## 6. Acceptance criteria

- Probe types have distinct semantics.
- Probe execution is bounded.
- Health results include appropriate freshness and failure reasons.
- Process restart decisions are separated from regional failover decisions.
- Physical and mission state is not inferred from process health.
