# Blue-Green Deployment

## 1. Purpose

Describe a release pattern that maintains separate old and new deployment environments and switches traffic only after validation.

## 2. Environment Model

- **Blue:** current serving deployment.
- **Green:** candidate deployment.
- **Traffic controller:** directs eligible traffic to the selected environment.
- **Validation suite:** verifies health, contracts and critical workflows.
- **Release controller:** records promotion and rollback decisions.

Blue and green may share infrastructure, but shared dependencies must be explicitly assessed for compatibility and blast radius.

## 3. Preconditions

The candidate must use compatible API and event schemas, support the current database state, have valid secrets and service identities, and pass critical readiness checks.

## 4. Stateful Workloads

Blue-green deployment is straightforward only when the workload is sufficiently stateless. Stateful services, Kafka consumers and mission-owning services require explicit handoff, consumer-group coordination, lease management and fencing.

Do not run two active owners for the same mission simply because both environments are healthy.

## 5. Database Compatibility

Use backward-compatible schema changes before traffic switching. Keep the old version operational during the compatibility window. Destructive schema cleanup occurs only after rollback to the old application is no longer required.

## 6. Traffic Switch

Switch traffic using a controlled routing change, then observe the new environment. Preserve enough capacity to switch back where the dependency architecture supports it.

## 7. Rollback

Switching traffic back is not equivalent to reversing durable side effects. Reconcile in-flight missions, commands, events and reservations under the owning service's recovery procedure.

## 8. Acceptance

Demonstrate the switch, validation, rollback and state reconciliation in a representative environment before using the pattern for high-risk services.