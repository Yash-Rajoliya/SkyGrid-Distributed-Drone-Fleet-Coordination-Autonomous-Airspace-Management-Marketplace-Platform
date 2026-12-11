# Exactly-Once vs At-Least-Once

## 1. Purpose

This document clarifies delivery semantics and the distinction between processing a message and producing a real-world effect.

## 2. At-Most-Once

A message is delivered or processed zero or one times, but failures can cause loss. This may be acceptable for selected disposable updates, but is generally unsuitable for critical commands or durable business events without compensating safeguards.

## 3. At-Least-Once

The system retries until processing succeeds or the configured retry policy terminates. Duplicates are possible, so consumers must be idempotent. This is a practical default for durable event processing.

## 4. Exactly-Once Processing

Some brokers and processing frameworks offer exactly-once guarantees within defined transactional boundaries. These guarantees do not automatically include external databases, arbitrary HTTP APIs, S3, or physical drone execution.

## 5. Recommended Pattern

- Use stable event and command IDs.
- Commit local state and outbox records atomically.
- Publish with retry.
- Process consumers idempotently.
- Track consumer offsets and durable processing state.
- Reconcile external side effects whose outcomes are uncertain.

## 6. Physical Effects

A broker transaction cannot prove exactly-once movement or action by a drone. Device-level idempotency, sequence enforcement, acknowledgements, and physical-state reconciliation are required. If device capabilities are insufficient, represent the outcome as uncertain rather than claiming exactly-once execution.

## 7. Related Documents

- `idempotency.md`
- `duplicate-command-prevention.md`
- `state-reconciliation.md`