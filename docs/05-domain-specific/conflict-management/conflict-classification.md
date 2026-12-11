# Conflict Classification

## 1. Purpose

Conflict Classification assigns a structured category and urgency to detected incompatibilities so that the platform can select an appropriate resolution workflow.

Classification prioritizes response; it does not replace mandatory safety evaluation.

## 2. Classification Dimensions

A conflict may be classified by:

- **Type:** trajectory, separation, corridor capacity, altitude, airspace, reservation, or data-quality issue.
- **Status:** predicted, active, mitigated, unresolved, or closed.
- **Urgency:** policy-defined response urgency.
- **Confidence:** quality and uncertainty of the evidence.
- **Scope:** local, regional, or cross-region.
- **Impact:** affected missions, route segments, and shared resources.
- **Response requirement:** replan, coordinate, hold, escalate, or invoke an approved emergency procedure.

The precise urgency thresholds must be defined by the applicable safety policy.

## 3. Inputs

Classification consumes the conflict assessment, current trajectory versions, applicable separation rules, predicted time to closest approach where available, vehicle response capabilities, and input-quality indicators.

## 4. Classification Workflow

1. Validate the assessment and its versions.
2. Determine the conflict category.
3. Evaluate severity against the applicable policy.
4. Evaluate evidence confidence and data freshness.
5. Determine affected missions and operational scope.
6. Select the permitted response class.
7. Record the classification and reason codes.
8. Notify the responsible resolution workflow.

## 5. Uncertainty Handling

Low-confidence evidence must remain explicitly marked. Depending on the policy, uncertainty may increase urgency, require additional evidence, block new commitments, or trigger conservative handling.

The system must not downgrade a conflict merely because one input source is unavailable.

## 6. Reclassification

New telemetry, revised trajectories, or updated policy may change classification. Reclassification creates a new version and retains the earlier assessment for audit.

A conflict is not considered mitigated solely because its classification changed.

## 7. Audit and Metrics

Record classification inputs, policy version, reason codes, actor or service, and subsequent outcome. Measure reclassification frequency, unresolved duration, and the relationship between predicted urgency and observed events.

## 8. Testing

Test conflicting evidence, stale assessments, policy boundary values, simultaneous updates, and cases where uncertainty changes the permitted response.