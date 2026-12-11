
# Control Plane and Data Plane Separation

## 1. Purpose

This document defines the separation between platform management capabilities and regional operational execution.

The separation is intended to reduce unnecessary global dependencies, clarify authority, and allow regional operations to continue within approved limits when administrative services are unavailable.

## 2. Separation Model

| Concern | Control plane | Data plane |
|---|---|---|
| Primary role | Governance, configuration, identity integration, regional coordination | Regional operational requests and execution workflows |
| Typical state | Policies, configuration versions, regional metadata | Mission, fleet, airspace, command, and telemetry state assigned to the region |
| Latency profile | Administrative and coordination needs | Workload-specific operational latency |
| Failure concern | Stale or unavailable governance/configuration | Interrupted or degraded mission and command processing |
| Authority | Defines and distributes approved policy | Enforces policy in the applicable workflow |
| Recovery | Restore configuration and coordination capability | Recover operational state and reconcile physical outcomes |

## 3. Requirements

- Control-plane services MUST NOT become implicit owners of every regional operational entity.
- Data-plane services MUST validate the applicable policy version and authorization context.
- Regional operation during control-plane outage MUST be bounded by explicit policy and freshness rules.
- Required policy revocation behavior MUST be defined for unreachable regions.
- Control-plane and data-plane identities MUST be authenticated and scoped.
- Both planes MUST emit sufficient observability and audit evidence.
- Configuration propagation MUST be versioned and its status observable.

## 4. Configuration and Policy Lifecycle

1. An authorized owner proposes a policy or configuration change.
2. Required review and approval occur.
3. The change is versioned and persisted.
4. Distribution targets receive the approved version.
5. Consumers validate integrity, schema, scope, and compatibility.
6. Consumers activate the version according to the defined policy.
7. Activation status and failures are reported.
8. Rollback or corrective updates follow the approved change procedure.

## 5. Outage Behavior

If the control plane is unavailable, a regional service must determine whether its cached configuration remains valid for the requested operation.

If required policy validity cannot be established, the affected operation must follow its defined safe behavior. The system must not silently extend a safety-sensitive policy's validity or assume a permissive default.

## 6. Security Implications

Separation reduces unnecessary coupling but does not remove trust. Control-plane updates can affect many regions and therefore require strong authorization, integrity protection, auditability, and controlled rollout.

Regional enforcement must independently validate the received policy and reject malformed or unauthorized updates.

## 7. Verification

Test stale configuration, partial propagation, policy revocation, global service outage, regional disconnection, and recovery after configuration divergence.

## 8. Acceptance

The separation is accepted when authority boundaries, regional outage behavior, policy freshness, propagation, and recovery are demonstrated through documented tests.
