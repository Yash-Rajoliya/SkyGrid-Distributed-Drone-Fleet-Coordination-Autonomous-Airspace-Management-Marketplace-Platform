# Flight Safety Rules

## 1. Purpose

Flight Safety Rules define the mandatory operational constraints applied to flight planning, mission activation, in-flight reassessment, and recovery.

This document specifies the rule framework. Actual numeric limits and jurisdiction-specific obligations must come from approved, controlled policy sources; they must not be guessed or embedded as undocumented constants.

## 2. Rule Categories

- Vehicle and payload capability.
- Operational authorization.
- Airspace and geofence compliance.
- Altitude and vertical-profile limits.
- Horizontal and vertical separation.
- Weather and environmental conditions.
- Battery reserve and recovery feasibility.
- Route and corridor validity.
- Communication and control-link requirements.
- Operating-mode and supervision requirements.
- Emergency response and termination conditions.

## 3. Rule Metadata

Every rule should define:

- Stable rule ID and version.
- Scope and applicable jurisdiction.
- Subject and operation types.
- Required inputs and authoritative source.
- Thresholds, units, and boundary semantics.
- Effective interval.
- Severity and decision behavior.
- Failure reason code.
- Required response and escalation path.
- Test cases and approval evidence.

## 4. Evaluation Lifecycle

Rules are evaluated during candidate planning, mission activation, route changes, relevant in-flight updates, and command dispatch when the rule applies at that boundary.

A prior successful evaluation does not guarantee that the operation remains valid after an input or policy change.

## 5. Hard Constraints and Optimization

Safety rules are hard constraints. A route cannot compensate for a separation violation by being faster, cheaper, or more energy-efficient.

Optimization is permitted only among candidates that satisfy all mandatory rules.

## 6. Data Quality

Rules must define how stale, missing, contradictory, or low-confidence inputs are handled. The response may be denial, indeterminate status, reduced operating scope, or an approved emergency procedure.

The response must be explicit and testable.

## 7. Jurisdiction and Policy Changes

The platform records the jurisdiction and policy version used for each evaluation. Cross-region missions must apply the appropriate policies to each segment and transition.

New restrictions trigger impact analysis and reassessment of affected missions.

## 8. Governance

Rule changes require review by designated safety and operational authorities, regression testing, versioned rollout, and rollback procedures.

## 9. Verification

Test boundary values, unit conversion, coordinate transformations, effective-time transitions, conflicting rules, stale data, and concurrent policy updates.

Every rule must have traceable tests linking requirements, implementation, and operational evidence.