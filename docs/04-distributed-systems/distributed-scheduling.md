# Distributed Scheduling

## 1. Purpose

Distributed scheduling allocates planning, optimization, ingestion, archival, and other tasks across regional cells and workers while respecting ownership, deadlines, capacity, and safety constraints.

## 2. Scheduling Inputs

Inputs may include task priority, region, tenant quota, resource requirements, deadlines, mission ownership, data locality, safety class, and retry count.

## 3. Scheduling Principles

- Separate safety-critical mission work from best-effort batch work.
- Prefer data-local execution where it does not violate policy.
- Apply per-tenant and per-region quotas.
- Avoid unbounded queues.
- Make scheduled tasks idempotent and recoverable.
- Use leases and fencing for exclusive work.
- Reserve capacity for emergency and safety-critical processing.
- Treat AI/optimization output as a candidate, not an authorization.

## 4. Fairness and Priority

Define priority classes and starvation protection. High-priority work may preempt lower-priority compute tasks, but cannot override hard safety invariants. Emergency commands follow their dedicated authorization and preemption policy.

## 5. Duplicate Scheduling

Workers may receive a task more than once after retries or failover. Use stable task IDs, durable task state, and idempotent completion records. Lease expiry triggers reconciliation rather than blind repetition for physical actions.

## 6. Autoscaling

Scale workers using queue age, lag, CPU, memory, and task latency. Apply cooldowns and capacity limits to avoid oscillation. Autoscaling must not remove the reserved capacity needed for safety workflows.

## 7. Related Documents

- `backpressure.md`
- `load-shedding.md`
- `mission-ownership.md`
- `../02-architecture/architecture-scalability.md`