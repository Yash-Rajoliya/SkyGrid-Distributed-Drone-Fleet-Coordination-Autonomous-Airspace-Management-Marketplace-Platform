# Autonomy Regression Testing

## 1. Purpose

Detect behavior changes in AI-assisted planning, optimization and autonomous mission execution.

## 2. Components Under Test

- Planner and research agents.
- Route and fleet optimization models.
- Policy-engine integration.
- Model selection and inference wrappers.
- Confidence and uncertainty handling.
- Human-in-the-loop approval workflows.
- Mode transition, takeover and resume behavior.

## 3. Golden Scenarios

Maintain versioned scenarios covering ordinary operations, rare constraints, adversarial inputs, conflicting recommendations, missing data and changing environmental conditions.

Golden outputs should not require identical wording from nondeterministic language models. Compare structured decisions, required constraints, tool usage, policy outcomes and measurable quality criteria.

## 4. Safety and Authority

Assert that AI cannot grant itself authorization, bypass deterministic safety gates, modify command-signing policy or suppress required human approval.

Invalid, ungrounded or incomplete model output must be rejected or handled through an approved fallback.

## 5. Quality Measures

Measure route feasibility, constraint violations, plan quality, calibration where applicable, tool-call validity, latency, cost, abstention behavior and escalation rate. A single aggregate score must not conceal safety-critical failures.

## 6. Model and Prompt Versioning

Record model identifier, model version where available, prompt/template revision, retrieval corpus version, tool schema, policy version, sampling settings and evaluation dataset.

## 7. Nondeterminism

Use fixed settings and deterministic stubs when testing application logic. For live model evaluations, use repeated runs, explicit tolerances and structured result comparison.

## 8. Release Gate

Model upgrades and prompt changes require regression evidence. Any safety-boundary violation blocks release regardless of improvements in average planning quality.