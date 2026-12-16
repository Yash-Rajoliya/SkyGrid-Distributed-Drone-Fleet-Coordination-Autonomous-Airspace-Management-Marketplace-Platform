
# ADR-010: AI Is Advisory; Safety Is Authoritative

- **Status:** Accepted
- **Decision type:** AI governance and operational safety

## Context

The platform may use AI and optimization models for route candidates, demand forecasting, fleet allocation, anomaly detection, mission prioritization, and operator assistance. These models can be probabilistic, uncertain, stale, or incorrect.

Physical drone operations require deterministic authorization and safety controls that remain enforceable regardless of model behavior.

## Decision

AI and learned optimization components are advisory decision-support systems. They may propose candidate plans, rankings, classifications, or actions, but they cannot independently authorize physical commands or override mandatory safety policy.

All candidate decisions must pass through the appropriate authoritative path:

1. Validate output schema, provenance, scope, and freshness.
2. Resolve current authoritative mission, fleet, airspace, and policy state.
3. Evaluate deterministic safety and authorization constraints.
4. Enforce mode-specific approval and human-in-the-loop requirements.
5. Bind approval to the applicable versions and command intent.
6. Apply sequencing, expiry, idempotency, and command-signing controls.
7. Verify outcomes using trusted receipts and telemetry.

An indeterminate safety result is not approval. AI confidence is not a substitute for safety evidence.

## Alternatives Considered

1. **Allow the AI agent to issue commands directly:** Rejected because it merges proposal generation with authorization and safety enforcement.
2. **Use model confidence as the primary safety gate:** Rejected because confidence does not prove constraint satisfaction.
3. **Use AI only for offline analytics:** Safer but unnecessarily limits approved advisory and planning use cases.

## Consequences

### Positive

- Separates probabilistic proposals from safety-critical authority.
- Enables model experimentation without granting models unrestricted command privileges.
- Supports model versioning, evaluation, rollback, and auditability.

### Negative and Risks

- Adds validation and authorization stages to workflows.
- Model improvements do not automatically improve operational safety.
- Feature drift, stale context, prompt injection, and malformed output remain risks.
- Deterministic checks themselves require correct requirements, implementation, and testing.

## Governance Requirements

- Version models, prompts where applicable, feature definitions, and evaluation datasets.
- Define approved operational scope for each model.
- Monitor quality, drift, latency, abstention, and failure modes.
- Restrict tool permissions and isolate untrusted content.
- Maintain fallback behavior that does not bypass safety.
- Require explicit approval for changes that affect safety-sensitive behavior.

## Validation Criteria

- Tests prove that model output cannot skip authorization or mandatory safety gates.
- Invalid, stale, uncertain, or adversarial outputs are rejected or escalated.
- Model changes undergo regression and simulation testing.
- Audit evidence links proposals, model versions, policy versions, decisions, and outcomes.

## Review Triggers

Reassess if a proposed model receives additional operational authority or if a new autonomy capability changes the risk boundary.

## Related Decisions

- ADR-011: Human Takeover and Emergency Preemption
- ADR-008: Regional-Cell Architecture
