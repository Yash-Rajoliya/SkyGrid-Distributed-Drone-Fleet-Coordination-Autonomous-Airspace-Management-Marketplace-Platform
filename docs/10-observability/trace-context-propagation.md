# Trace Context Propagation

## 1. Purpose

Trace-context propagation preserves causal relationships across service calls, message brokers, scheduled tasks, and background workers.

## 2. Synchronous requests

Use standard trace-context propagation for supported HTTP and RPC calls. Instrumentation should preserve the caller's trace context while creating a new span for the receiving operation.

Validate incoming headers and avoid trusting trace attributes for authentication, authorization, or tenant identity.

## 3. Kafka and asynchronous messaging

Propagate trace context in message headers. Producers should create spans for publishing, and consumers should create processing spans linked to the originating context as appropriate.

For batch consumption, use span links or batch-level context where one parent-child relationship would misrepresent causality.

## 4. Long-running workflows

Persist the necessary correlation and trace-link metadata with durable workflow state when permitted. When a later workflow stage starts independently, create a new trace and link it to the original rather than keeping a trace open indefinitely.

## 5. Retries and dead-letter queues

Record retries as distinct attempts while preserving the logical operation identity. Include the original event reference and failure context in dead-letter metadata, subject to data-minimization rules.

Do not let a trace identifier serve as an idempotency key. Trace context is observability metadata, not a correctness or authorization mechanism.

## 6. Sampling and baggage

Sampling decisions should follow the configured tracing policy. Baggage must be limited to approved, non-sensitive fields; never propagate secrets or unrestricted user-provided values.

## 7. Acceptance criteria

- Trace context crosses supported protocols and broker boundaries.
- Retries and asynchronous tasks retain causal links.
- Invalid or missing context does not break business processing.
- Trace metadata is not used as a security or idempotency control.
