# Model Card: Autonomy Decision Support

## Model identity

| Field | Value |
|---|---|
| Model family | Decision-support classifier or ranking model |
| Model identifier | autonomy-decision-support |
| Artifact version | Not yet trained or released |
| Model owner | Autonomy engineering |
| Serving component | Autonomy engine |
| Status | Design specification |
| Intended deployment | Offline evaluation and shadow mode first |

No trained model artifact or empirical performance result is included in
this repository specification.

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
- Claiming operational safety from offline model scores alone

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

## Training data requirements

- Traceable provenance and usage permissions
- Documented labeling guidelines
- Mission-level and time-aware data splits
- Representation of normal and degraded conditions
- Explicit labels for takeover, emergency, abort, and communication loss
- Duplicate detection and leakage analysis
- Dataset and preprocessing versioning
- Privacy and retention review

Rare and severe events require careful evaluation; aggregate accuracy alone
is insufficient.

## Evaluation dimensions

- Macro F1 and per-class precision/recall
- False-negative rates for critical exception classes
- Calibration and uncertainty quality
- Robustness to missing and stale features
- Performance under distribution shift
- Inference latency and resource consumption
- Decision stability across repeated equivalent inputs
- Override and operator-escalation rates

## Safety and fairness considerations

Model errors may disproportionately affect regions, drone profiles, weather
conditions, or mission types underrepresented in the dataset. Report metrics
by meaningful operational slice and document sample counts.

The model must not be the sole mechanism for detecting a safety-critical
condition. Independent deterministic rules must remain in force.

## Limitations

- No trained weights are supplied.
- No dataset or evaluation results are supplied.
- No calibration evidence is available.
- Synthetic scenarios do not establish physical-flight performance.
- Confidence scores are not safety probabilities unless explicitly
  calibrated and independently evaluated.

## Release requirements

A production candidate requires reviewed datasets, reproducible training,
independent evaluation, a model artifact digest, documented failure modes,
shadow-mode evidence, rollback support, and explicit approval from the
responsible safety and platform owners.