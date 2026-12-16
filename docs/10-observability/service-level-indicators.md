# Service-Level Indicators

## 1. Purpose

Service-level indicators (SLIs) are quantitative measures of service behavior that can be evaluated against service-level objectives.

Each SLI must describe a user- or operator-relevant property with an explicit measurement method.

## 2. Recommended SLI categories

| Category | Example indicator | Measurement considerations |
|---|---|---|
| Availability | Valid requests completed successfully | Define eligible requests and valid outcomes |
| Latency | Requests completed within a duration objective | Use histograms and an explicit percentile or threshold |
| Correctness | Valid state transitions completed correctly | Validate authoritative state and transition rules |
| Freshness | Data available within an acceptable age | Define source timestamp, ingestion timestamp, and clock assumptions |
| Event processing | Events processed within a time budget | Measure event age, consumer lag, and terminal outcome |
| Workflow completion | Eligible workflows reach a defined terminal state | Define exclusions, cancellations, and reconciliation states |
| Recovery | Recovery completes within an approved objective | Include data recovery, fencing, and reconciliation |
| Command reconciliation | Ambiguous command outcomes are resolved or escalated within policy | Do not count an unverified physical outcome as success |

## 3. SLI specification

For each SLI, document:
- Name and owner.
- User or operational function represented.
- Numerator and denominator, or distribution definition.
- Data source and query.
- Evaluation window.
- Exclusions and missing-data treatment.
- Region and service-tier dimensions.
- Known measurement limitations.

## 4. Goodhart's law and gaming

An SLI is not a complete definition of service quality. For example, fast rejection can improve latency while making the service less useful. Pair availability and latency with correctness, capacity, and workflow outcomes.

A deliberate safety pause should be classified according to the relevant contract rather than automatically treated as an application error or successful fulfillment.

## 5. Missing telemetry

Distinguish zero activity from absent metrics. If the telemetry source is unavailable, mark the SLI as unknown or report its data-quality limitation instead of inferring perfect availability.

## 6. Acceptance criteria

Every production SLO has a documented SLI with reproducible queries, known limitations, and a clear relationship to the service contract.
