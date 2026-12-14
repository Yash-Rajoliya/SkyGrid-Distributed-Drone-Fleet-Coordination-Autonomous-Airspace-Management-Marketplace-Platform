
# Decision Explanations

## 1. Overview

Decision Explanations defines how AI-generated recommendations and autonomous planning outputs are accompanied by understandable, traceable explanations.

The objective is to help operators, engineers, auditors, and authorized stakeholders understand what was recommended, which evidence influenced the recommendation, and what limitations apply.

An explanation is not a substitute for the underlying evidence or authoritative decision record.

## 2. Objectives

- Explain AI recommendations.
- Preserve input and model provenance.
- Identify important constraints.
- Communicate uncertainty and limitations.
- Support human review.
- Improve auditability.
- Avoid unsupported explanations.

## 3. Explanation Structure

A decision explanation should contain:

| Field | Description |
|---|---|
| Decision ID | Unique decision reference. |
| Workflow ID | Associated workflow. |
| Model ID | Model responsible for the recommendation. |
| Model Version | Exact model version. |
| Task Type | Type of recommendation generated. |
| Input References | Versioned source references. |
| Recommendation | Structured output. |
| Rationale | Main factors supporting the recommendation. |
| Constraints | Relevant constraints and policy references. |
| Uncertainty | Confidence and known limitations. |
| Alternatives | Other evaluated candidates, where available. |
| Validation References | Deterministic validation results. |
| Timestamp | Decision creation time. |

## 4. Explanation Categories

### 4.1 Input Explanation

Identifies the information used and its source.

### 4.2 Recommendation Explanation

Describes the proposed result and major contributing factors.

### 4.3 Constraint Explanation

Identifies restrictions that influenced or prevented a recommendation.

### 4.4 Uncertainty Explanation

Communicates missing data, prediction uncertainty, and known limitations.

### 4.5 Rejection Explanation

Explains why a candidate was rejected, using authoritative validation results where applicable.

## 5. Explainability Requirements

Explanations must:

- Reference actual input data.
- Identify the model and version.
- Distinguish evidence from assumptions.
- Avoid inventing causal relationships.
- Preserve relevant uncertainty.
- Identify unavailable information.
- Use terminology appropriate to the audience.

Generated explanations must not claim that a safety check passed unless an authoritative validation record confirms it.

## 6. Operator-Facing Explanations

Operator interfaces should present:

- Proposed action.
- Relevant mission context.
- Main reasons for the recommendation.
- Identified risks.
- Confidence and uncertainty.
- Alternative options.
- Required approvals.
- Validation status.

Critical restrictions should be visible without requiring the operator to interpret raw model output.

## 7. Audit and Traceability

Explanations should be linked to:

- Decision records.
- Model versions.
- Input references.
- Policy versions.
- Validation results.
- Human approvals.
- Final execution outcomes.

Audit records must be protected from unauthorized modification.

## 8. Explanation Generation

Explanation generation may use templates, deterministic transformations, or language models.

Language-model-generated explanations must be grounded in structured decision records and validated for consistency.

The explanation service must not alter the underlying decision or validation status.

## 9. Failure Handling

If an explanation cannot be generated:

- Preserve the original decision record.
- Return a structured explanation-unavailable status.
- Do not invent missing rationale.
- Allow authorized users to inspect underlying evidence.
- Escalate where explanation is required for approval.

## 10. Observability

Track:

- Explanation generation latency.
- Explanation failure rate.
- Missing provenance references.
- Unsupported statement detection.
- Human clarification requests.
- Explanation review outcomes.

## 11. Testing

- Provenance completeness tests.
- Explanation consistency tests.
- Unsupported-claim detection tests.
- Model-version traceability tests.
- Human readability reviews.
- Localization and accessibility tests.
- Explanation regeneration tests.

## 12. Design Principles

- Explanations are evidence-linked.
- Uncertainty is visible.
- Recommendations are distinct from authorization.
- Validation claims require authoritative evidence.
- Explanation failure does not rewrite decision history.
