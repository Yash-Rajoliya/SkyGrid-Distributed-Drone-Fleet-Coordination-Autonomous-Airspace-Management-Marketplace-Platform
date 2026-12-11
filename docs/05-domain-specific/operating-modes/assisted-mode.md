# Assisted Mode

## 1. Purpose

Assisted mode provides information, recommendations, or bounded automation to a human operator while the human retains the defined operational decision authority.

Assistance may include route suggestions, telemetry summaries, warnings, checklists, and proposed commands.

## 2. Responsibilities

The platform:
- Aggregates current operational information.
- Labels data freshness and uncertainty.
- Generates recommendations.
- Explains relevant constraints and reasons.
- Presents proposed actions for operator review.
- Applies normal authorization and safety controls to any accepted action.

The human operator evaluates recommendations within their authorized role.

## 3. Recommendation Boundary

Recommendations are advisory unless a separately approved policy explicitly authorizes a particular bounded automatic action.

An AI model's confidence score does not establish correctness, legality, or safety.

## 4. Workflow

1. Collect approved telemetry and operational context.
2. Validate freshness and provenance.
3. Generate a recommendation.
4. Check the recommendation against known constraints.
5. Present it with assumptions and warnings.
6. Accept, modify, or reject the recommendation through the authorized interface.
7. Validate the resulting action at the command boundary.
8. Record the recommendation and resulting decision.

## 5. Stale or Missing Data

Display uncertainty and stale-data indicators. Disable recommendations that depend on unavailable critical inputs when policy requires those inputs.

## 6. Model and Tool Security

Treat model output and external tool results as untrusted inputs. Validate structured output and prevent recommendations from injecting unauthorized commands or changing policy.

## 7. Audit

Where required, record the recommendation version, evidence references, operator decision, and resulting command reference.

## 8. Acceptance Criteria

- Recommendations do not automatically become commands unless explicitly authorized by policy.
- Critical missing data is surfaced.
- Human decisions remain subject to safety validation.
- AI components cannot modify authoritative state outside their permitted interfaces.