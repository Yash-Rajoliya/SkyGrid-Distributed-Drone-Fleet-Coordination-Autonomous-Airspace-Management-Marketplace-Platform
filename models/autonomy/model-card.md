# Model Card: Autonomy Decision Support

## Status and alignment

This model card describes the design specification and evaluation alignment
for `autonomy-decision-support`. No trained weights, completed training runs,
or empirical evaluation results are included in this repository. All claims
align with the protocol in `models/autonomy/evaluation.md` and treat
acceptance targets as proposed pre-release gates rather than measured results.

## Model identity

| Field | Value |
|---|---|
| Model family | Decision-support classifier or ranking model |
| Model identifier | autonomy-decision-support |
| Artifact version | Not yet trained or released |
| Model owner | Autonomy engineering |
| Serving component | Autonomy engine |
| Status | Design specification (evaluation protocol defined) |
| Intended deployment | Offline evaluation and shadow mode first |

## Intended use

Rank or classify candidate mission responses using validated mission,
telemetry, weather, route, and fleet context.

The output assists platform services in choosing among pre-approved workflows.
It must not bypass deterministic safety rules or human authority.

## Prohibited use

- Direct control of flight actuators
- Independent approval of flight commands
- Overriding an active human takeover
- Overriding emergency shutdown or preemption
- Treating missing telemetry as evidence of normal operation
- Granting permission to enter restricted or unreserved airspace
- Claiming operational safety or regulatory compliance from offline or
  simulated model scores alone

## Expected input domains

- Mission lifecycle state
- Battery and health telemetry
- Telemetry age and communication quality
- Route validation and conflict findings
- Weather and forecast data
- Region and airspace policy identifiers
- Human-takeover and emergency state

Each input needs a versioned schema and explicit handling for null, stale,
out-of-range, and contradictory values.

## Output contract

A response should contain:

- decision label;
- model version and feature-schema version;
- inference timestamp;
- confidence or uncertainty, when meaningful;
- explanation/rationale code;
- input snapshot reference;
- trace ID.

The consumer must validate this contract before processing the result.

## Training versus evaluation datasets

- **Training dataset:** Used strictly for model fitting and feature development.
- **Validation dataset:** Used for model selection, hyperparameter tuning, and
  threshold calibration.
- **Evaluation dataset:** Held-out benchmark used for final reporting; must
  not be tuned against or contaminated by near-duplicate telemetry or shared
  mission/time windows.

All splits require:

- Traceable provenance and usage permissions
- Documented labeling guidelines
- Mission-level, scenario-family, and time-aware grouping
- Representation of normal, degraded, and rare/critical exception conditions
- Explicit labels for takeover, emergency, abort, and communication loss
- Duplicate detection, leakage checks, and dataset/preprocessing/label digests
- Privacy and retention review

Rare and severe events require slice-level reporting; aggregate accuracy
alone is insufficient.

## Standardized evaluation dimensions and metrics

Evaluations align with `models/autonomy/evaluation.md` across:

- **Classification & critical exceptions:** Macro F1, per-class precision and
  recall, and false-negative rates for critical exception classes
- **Calibration & uncertainty:** Brier score / calibration metrics and
  agreement between uncertainty and observed error rates
- **Robustness & drift:** Behavior under missing, stale, noisy, or out-of-range
  inputs, duplicate/out-of-order events, and feature/prediction drift
- **Runtime & operations:** p50, p95, p99 inference latency, error rate,
  decision stability across equivalent inputs, and operator override,
  escalation, and rollback rates

Report confidence intervals and sample counts, especially for rare events.

## Safety and fairness considerations

Model errors may disproportionately affect specific regions, drone profiles,
weather conditions, conflict densities, or mission types underrepresented in
the dataset. Report metrics by operational slice with sample counts and
false-negative breakdowns.

The model must not be the sole mechanism for detecting a safety-critical
condition. Independent deterministic safety and policy checks remain
mandatory.

## Limitations

- **No trained model or data:** No trained weights, training datasets, or
  measured evaluation metrics exist in this specification.
- **Unverified calibration:** Confidence or uncertainty scores are not safety
  probabilities unless explicitly calibrated and independently verified on held-out
  data.
- **Simulation gap:** Synthetic scenarios and deterministic replays do not
  capture all physical flight dynamics, hardware faults, or environmental edge
  cases, and cannot prove real-world safety or zero failure probability.
- **Non-authoritative output:** Model recommendations cannot authorize flight
  execution or supersede human takeover or emergency preemption.

## Release requirements

A production candidate requires reviewed and separated datasets, reproducible
training, independent evaluation against `models/autonomy/evaluation.md`, a
verified model artifact digest, documented failure modes and limitations,
shadow-mode evidence, rollback support, and explicit approval from
responsible safety and platform owners.