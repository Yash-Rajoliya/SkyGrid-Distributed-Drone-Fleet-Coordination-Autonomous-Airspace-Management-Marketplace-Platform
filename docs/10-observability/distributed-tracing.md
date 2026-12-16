# Distributed Tracing

## 1. Purpose

Distributed tracing records causal paths across synchronous requests, asynchronous messages, background jobs, and mission workflows.

## 2. Trace structure

A trace consists of spans representing operations. Spans should capture:
- Operation name and type.
- Start time, duration, and outcome.
- Service and deployment attributes.
- Trace and span identifiers.
- Parent-child relationships or links.
- Sanitized error information.
- Relevant domain identifiers where authorized.

## 3. Instrumentation

Instrument API gateways, mission orchestration, policy evaluation, safety evaluation, database calls, broker production and consumption, model inference, and command delivery boundaries.

Avoid creating excessive nested spans for trivial internal operations. Use consistent naming and semantic conventions.

## 4. Asynchronous messaging

Inject trace context into Kafka headers or equivalent message metadata. On consumption, continue the causal trace when appropriate or create a linked trace for long-running or batched processing.

For batch consumers, represent batch-level work efficiently and preserve references to relevant input events.

## 5. Sampling

Use a documented sampling strategy. Head sampling may reduce cost but cannot know the final outcome when the trace begins. Tail sampling can retain traces based on observed errors or latency, subject to collector capacity and retention constraints.

Critical audit evidence must not depend on sampled traces.

## 6. Error and latency analysis

Correlate slow spans with queue delay, dependency latency, retries, and saturation. Distinguish time spent waiting for a dependency from time spent executing application logic.

## 7. Acceptance criteria

- Context crosses supported service and event boundaries.
- Sampling and retention are documented.
- Errors and retries are represented accurately.
- Trace identifiers are not used as metric labels.
- Traces complement rather than replace durable workflow and audit records.
