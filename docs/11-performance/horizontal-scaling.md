# Horizontal Scaling

## 1. Purpose

Describe how services and workers scale across replicas, partitions and regional cells while respecting ownership and consistency boundaries.

## 2. Suitable Workloads

Stateless API gateways, validation workers, event consumers and independent optimization workers may scale horizontally when their dependencies and concurrency controls support it.

Stateful services require explicit sharding, ownership, replication and failover design. Adding replicas alone does not solve state coordination.

## 3. Scaling Signals

Use a combination of CPU, memory, request concurrency, latency, queue depth, Kafka lag, processing rate and application-specific saturation indicators. Avoid relying on CPU alone for I/O-bound or queue-bound services.

## 4. Kubernetes Scaling

Use resource requests and limits, readiness checks, disruption budgets and controlled rollout settings. Configure scaling stabilization to prevent oscillation. Ensure startup and dependency warm-up do not create a synchronized traffic surge.

## 5. Kafka Consumers

Consumer scaling is constrained by partition count, partition skew and downstream capacity. Scale based on lag and processing delay, not just aggregate CPU. Avoid scaling consumers so aggressively that they overload PostgreSQL or downstream APIs.

## 6. Regional Cells

Regional cells isolate workload and failure domains. Route work to the cell that owns the relevant operational state. Cross-region routing must not create competing writers for a mission or resource.

## 7. Ownership and Fencing

Mission ownership transitions use durable leases and fencing tokens. A stale replica must not commit updates or issue commands after losing ownership. Autoscaling and rolling deployment must respect in-flight work and ownership transfer.

## 8. Scale-In

Gracefully stop accepting new work, drain or checkpoint supported tasks, commit offsets safely and release ownership using the approved protocol. For physical commands with uncertain outcomes, reconcile before resuming elsewhere.

## 9. Acceptance

Test scale-out delay, scale-in, uneven load, pod termination, rolling deployment, zone loss and dependency saturation. Confirm that scaling improves throughput without duplicating exclusive work or weakening command safety.