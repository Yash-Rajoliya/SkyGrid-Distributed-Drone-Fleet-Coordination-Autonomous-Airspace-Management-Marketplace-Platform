
# Operational Runbooks

## Purpose

This directory contains actionable procedures for diagnosing and responding to incidents affecting the Drone Fleet Coordination & Airspace Marketplace platform.

Runbooks are designed for trained responders operating under the organization's incident-management, security, and safety policies.

## Response Principles

1. Protect people and physical operations before restoring throughput.
2. Establish incident ownership and scope.
3. Preserve logs, audit evidence, and relevant state before destructive changes.
4. Distinguish confirmed facts from assumptions.
5. Restrict unsafe actions when critical dependencies or state are unknown.
6. Use bounded retries and reversible mitigations where possible.
7. Verify results before closing the incident.
8. Document every consequential action.

## Standard Response Loop

Detect → Triage → Contain → Diagnose → Mitigate → Validate → Recover → Review.

## Severity and Authority

Use `docs/14-operations/incident-severity.md`, `incident-management.md`, and `escalation-policy.md` for severity classification and escalation. Do not invent severity levels or response-time commitments locally.

Security incidents also follow the organization's incident-response and evidence-preservation policy.

## Runbook Safety

- A missing heartbeat is not proof that a drone is safely stopped.
- A timeout is not proof that a command was not executed.
- A reservation is not flight authorization.
- AI recommendations do not override deterministic safety gates.
- Never blindly replay a physical command.
- If mission ownership is ambiguous, block conflicting ownership transitions.
- If the safety engine is unavailable, do not bypass it to restore throughput.

## Before Execution

Confirm the affected environment, operator authorization, change risk, current deployment version, and available rollback path. For production actions, follow the approved change and incident procedures.

## After Execution

Record symptoms, timeline, impact, evidence, actions, state changes, unresolved risks, and follow-up work. Close the incident only when recovery criteria are met and outstanding restrictions have an accountable owner.
