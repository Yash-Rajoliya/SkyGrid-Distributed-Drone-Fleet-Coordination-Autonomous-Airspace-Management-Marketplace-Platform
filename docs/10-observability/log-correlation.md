# Log Correlation

## 1. Purpose

Log correlation connects events across service boundaries so investigators can follow a request, workflow, mission, or command through the platform.

## 2. Correlation identifiers

Use identifiers according to their meaning:
- `trace_id`: distributed execution context.
- `request_id`: a specific inbound request.
- `workflow_id`: a long-running business or orchestration workflow.
- `mission_id`: a domain mission.
- `event_id`: a unique event identity.
- `command_id`: a specific command intent or delivery record.
- `correlation_id`: a stable identifier linking related operations where no single trace spans the full lifecycle.

Do not reuse one identifier for unrelated concepts.

## 3. Propagation

Carry appropriate identifiers through HTTP headers, message headers, durable workflow metadata, and structured log fields. Validate externally supplied values and apply length and character restrictions.

A background process may create a new trace while retaining the workflow or correlation identifier from the originating request.

## 4. Asynchronous and long-running workflows

Mission workflows may outlive individual traces. Correlate later stages through durable domain identifiers and explicit links to prior trace context. Do not require one trace to remain open for the entire mission duration.

## 5. Security and privacy

Avoid putting sensitive information into identifiers. Use opaque IDs instead of customer names, phone numbers, exact addresses, or other personal information. Apply access control to searches across tenant and regional boundaries.

## 6. Investigation workflow

1. Start from an incident, alert, or user-visible failure.
2. Locate the relevant request, mission, workflow, or command identifier.
3. Find correlated logs and traces.
4. Compare application intent with durable domain records.
5. Inspect authoritative receipts and telemetry for physical outcomes.
6. Record the evidence and conclusion in the incident timeline.

## 7. Acceptance criteria

Correlation fields are consistent, propagated across supported boundaries, searchable, and validated. Correlated logs aid investigation but do not replace authoritative domain records.
