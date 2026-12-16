# Observability Architecture

## 1. Purpose

The observability architecture collects and correlates telemetry across global services, regional cells, asynchronous workers, data stores, and physical-operation workflows.

## 2. Logical architecture

### Instrumentation layer

Services emit OpenTelemetry traces, counters, histograms, structured logs, and selected domain events. Instrumentation should use shared semantic conventions and stable resource attributes.

### Collection layer

Collectors receive telemetry, apply approved filtering and enrichment, batch records, and export to the relevant backends. Collector queues and resource limits must be bounded.

### Storage and query layer

- Metrics backend: time-series queries, SLI calculations, and alert evaluation.
- Log backend: structured search and incident investigation.
- Trace backend: distributed request and workflow analysis.
- Audit storage: durable records for policy, authorization, and critical state transitions.
- Analytical storage: historical trends and approved business reporting.

Operational log and trace retention does not replace the retention policy for authoritative mission or audit records.

## 3. Correlation model

Use a consistent set of identifiers where applicable:
- `trace_id`
- `span_id`
- `request_id`
- `workflow_id`
- `mission_id`
- `event_id`
- `command_id`
- `correlation_id`
- `region_id`
- `cell_id`
- `tenant_id` or an approved privacy-preserving equivalent

Identifiers must be validated, scoped, and protected against untrusted high-cardinality injection.

## 4. Asynchronous boundaries

Propagate trace context through message headers and workflow metadata. When the original trace cannot be propagated, create a new trace and link it to the producer context where supported.

Batch processing should preserve links to representative input events or workflow IDs without creating one span per item at unbounded scale.

## 5. Reliability of observability

Telemetry export must not indefinitely block mission processing. Use bounded buffers, retry limits, sampling, and controlled dropping of low-priority diagnostic data. Preserve required audit records through their separate durable path.

## 6. Access and data protection

Apply role-based access, tenant isolation, redaction, retention, and query auditing. Restrict sensitive flight paths, operator identities, and security-related attributes to authorized roles.

## 7. Acceptance criteria

- Critical services are instrumented consistently.
- Asynchronous causality is traceable.
- Telemetry loss and collector saturation are observable.
- Audit evidence has a distinct durability and access contract.
- Observability backends are not authoritative for mission or safety state.
