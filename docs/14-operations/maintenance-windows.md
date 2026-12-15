# Maintenance Windows

## 1. Purpose

Coordinate planned maintenance while limiting disruption to platform services and active operational workflows.

## 2. Maintenance Scope

Examples include infrastructure upgrades, database maintenance, certificate rotation, broker upgrades, index maintenance, network changes and regional capacity adjustments.

## 3. Planning

Record the purpose, affected services and regions, expected impact, duration estimate, dependencies, owner, approver, communications plan and recovery procedure.

## 4. Operational Constraints

Maintenance scheduling must account for active missions, fleet connectivity, airspace or environmental constraints, peak demand and required operational coverage. The exact no-go periods and approval rules are defined by the applicable operational policy.

## 5. Pre-Maintenance Checks

Verify backups, service health, capacity, compatibility, access, monitoring and rollback or recovery steps. Confirm that the maintenance target and environment are correct.

## 6. Execution

Use a controlled sequence, observe health after each major step and stop if defined abort conditions occur. Avoid making unrelated changes during the same window.

## 7. Stateful Services

For database, Kafka or mission-owning services, coordinate draining, replication, consumer ownership, fencing and recovery. Never assume that restarting a component safely resolves ambiguous command outcomes.

## 8. Communication

Notify affected operators and service owners before, during and after maintenance according to policy. Publish status changes and unexpected extension notices.

## 9. Closure

Verify critical workflows, consistency, monitoring and access. Record the actual duration, issues, recovery actions and follow-up work.

## 10. Emergency Maintenance

Emergency maintenance follows the approved emergency-change process and receives retrospective review.