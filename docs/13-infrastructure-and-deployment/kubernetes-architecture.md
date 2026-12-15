# Kubernetes Architecture

## 1. Purpose

Define Kubernetes deployment conventions for the platform's stateless services, event consumers, scheduled jobs and supporting workloads.

## 2. Workload Types

- Deployments for stateless APIs and workers.
- StatefulSets or managed services where stable stateful identity is necessary.
- Jobs and CronJobs for bounded maintenance or batch tasks.
- Separate worker pools for optimization and other resource-intensive work.
- Dedicated namespaces and service accounts for workload isolation.

The choice of Kubernetes resource must match the application's persistence and recovery model.

## 3. Namespace and Identity

Use namespaces to group workloads by trust boundary, ownership or environment. Apply least-privilege service accounts and workload identity. Avoid broad cluster-admin permissions for application workloads.

## 4. Resources and Scheduling

Define CPU and memory requests and limits based on measured workload behavior. Use affinity, topology spread and disruption budgets where needed. Keep optimization workloads from starving command and safety services.

## 5. Health Probes

- **Startup probe:** determines whether initialization has completed.
- **Liveness probe:** detects a process that cannot recover without restart.
- **Readiness probe:** indicates whether the instance can safely receive its intended traffic.

A readiness failure should remove an instance from ordinary traffic; it must not automatically imply that in-flight mission work can be discarded.

## 6. Autoscaling

Scale using appropriate resource and application signals, including request concurrency, queue depth and Kafka lag. Account for partition limits and downstream database capacity.

## 7. Disruption and Shutdown

Use graceful termination, adequate shutdown budgets, readiness changes and controlled consumer draining. Workloads that own missions must release or transfer ownership through the approved lease and fencing protocol.

## 8. Security

Require trusted images, vulnerability scanning, restricted capabilities, read-only filesystems where feasible, secret references and network policies. Enforce admission policies appropriate to the environment.

## 9. Deployment

Use immutable image tags or digests, reviewed manifests, controlled rollout settings and automated health verification. A pod being Ready does not prove the safety of every operation it may execute.

## 10. Operations

Monitor restarts, pending pods, resource throttling, eviction, scheduling failures, rollout stalls and dependency health. Test node drains and cluster upgrades against representative in-flight workloads.