# Readiness and Liveness

## 1. Purpose

Readiness and liveness answer different questions and must be configured independently.

- **Liveness:** should this process continue running, or is restart required?
- **Readiness:** should this instance receive a particular class of traffic now?

## 2. Liveness

Liveness should detect unrecoverable process-level conditions, such as a permanently blocked event loop or a failed internal runtime invariant. It should not fail merely because a remote dependency is unavailable.

Aggressive liveness failures can create restart storms during a regional dependency outage.

## 3. Readiness

Readiness should reflect whether the instance can safely handle its assigned requests. It may depend on initialization, schema compatibility, required credentials, critical dependency access, ownership role, and available capacity.

A service may be ready for read-only requests but not ready for authoritative mutations. If the platform supports this distinction, expose separate capabilities or route classes instead of relying on one overloaded readiness flag.

## 4. Stateful services and ownership

A standby instance must not receive authoritative write traffic until ownership is valid. During failover, verify the current lease and fencing epoch. A stale owner must be prevented from committing mutations even if its liveness and readiness probes still succeed.

## 5. Startup and shutdown

On startup, load configuration, validate dependencies, initialize consumers, and establish the appropriate role before accepting traffic. During shutdown, withdraw readiness, stop new work, finish or persist bounded in-flight operations, and leave uncertain side effects available for reconciliation.

## 6. Acceptance criteria

- Liveness does not depend on every remote service being healthy.
- Readiness is capability- and role-aware.
- Stateful ownership is enforced by authoritative fencing, not probes alone.
- Shutdown preserves durable work and exposes uncertain outcomes.
