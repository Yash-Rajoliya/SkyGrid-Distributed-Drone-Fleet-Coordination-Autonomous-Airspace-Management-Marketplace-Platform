# Availability Model

## 1. Purpose

This document defines how the platform measures availability for user-facing APIs, regional operations, mission workflows, and supporting services.

Availability must reflect the ability to perform a defined function correctly, not merely whether a process responds to a probe.

## 2. Availability dimensions

- **Endpoint availability:** eligible requests receive a valid response within the defined service contract.
- **Workflow availability:** a mission or reservation workflow can progress through required transitions.
- **Regional availability:** a region can perform the operational functions assigned to its cell.
- **Data availability:** authoritative state can be read or safely updated.
- **Command-path availability:** a permitted command can pass required policy, authorization, safety, and delivery controls.
- **Recovery availability:** a failed workflow can be reconciled and safely resumed, cancelled, or escalated.
- **Degraded availability:** a documented subset of functions remains available under explicit restrictions.

## 3. Service tiers

Each service should declare a tier based on its operational role. The tier defines:
- Availability objective.
- Latency and error objectives.
- Dependency assumptions.
- Data durability and consistency requirements.
- Recovery time and recovery point objectives.
- Permitted degradation modes.
- Escalation and incident severity.

Critical safety and command controls must be assessed separately from optional analytics or AI recommendation endpoints.

## 4. Measurement

Define eligible requests, exclusions, measurement windows, and success criteria. Do not count a response as successful when it returns a misleading result, violates the service contract, or claims a physical outcome that has not been verified.

For workflows, define completion events and time boundaries explicitly. A workflow that is correctly paused for safety should not necessarily be classified as an application failure; it should be measured against the relevant safety and workflow objectives.

## 5. Dependencies

Composite availability depends on dependency behavior and request-path design. Avoid multiplying independent availability percentages unless independence and dependency semantics are justified. Shared dependencies, correlated regional failures, and common control-plane bottlenecks can dominate real outcomes.

## 6. Reporting

Publish availability alongside latency, error rate, saturation, correctness indicators, and the number of operations left in an indeterminate state. Segment by region and service tier to expose localized failures.

## 7. Acceptance criteria

Each production service has an owner, explicit SLI/SLO definitions, a measurement method, approved objectives, and an operational response when the error budget is consumed.
