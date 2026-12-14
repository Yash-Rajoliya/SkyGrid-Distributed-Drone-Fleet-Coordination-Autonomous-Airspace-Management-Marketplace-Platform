# Consumer Idempotency

## 1. Purpose

Consumer idempotency ensures repeated delivery of the same logical event does not repeat an already committed business effect.

It is a domain correctness requirement, not merely a Kafka client setting.

## 2. Standard processing pattern

1. Read the event.
2. Authenticate or validate the source according to the trust boundary.
3. Validate envelope and schema.
4. Check event identity and domain version.
5. Begin a local transaction.
6. Insert the event ID into a deduplication ledger or verify an existing entry.
7. Apply the projection or domain transition if not already applied and if invariants pass.
8. Commit business state and deduplication record atomically.
9. Advance the consumer offset after commit.

A unique constraint on the deduplication key can prevent concurrent duplicate processing. The exact key must reflect event identity and consumer scope.

## 3. Deduplication keys

Use a stable logical event ID for delivery deduplication. Additional keys may be necessary for a business effect, such as a payment-provider idempotency key or a one-time workflow action identifier.

Do not deduplicate only by payload hash: two legitimate events can have identical payloads. Do not use a broker offset as the sole logical event identity because offsets are topic- and partition-specific.

## 4. Duplicate versus conflict

- **Duplicate:** Same logical event ID and equivalent content; return the previously committed outcome.
- **Identity conflict:** Same event ID but different immutable content; quarantine and alert.
- **Stale event:** Event version is older than the current projection; handle under the domain contract.
- **Version gap:** A required prior event is missing; defer, rebuild, or reconcile.
- **New event:** Apply only if schema, ownership, and domain invariants pass.

## 5. External side effects

For payment providers, notification services, and other external systems:

- Persist intended effects durably.
- Use provider-supported idempotency keys where available.
- Store provider request identifiers and outcomes.
- Reconcile uncertain requests rather than issuing repeated non-idempotent calls.
- Separate notification delivery attempts from the domain fact that triggered them.

## 6. Physical command boundary

A consumer may initiate a workflow that considers a physical command, but it must not treat idempotent event processing as proof of safe command execution.

The command path independently checks authorization, mission ownership and fencing, command expiry, sequence, safety policy version, signing, and trusted delivery. A repeated event must not create a second physical action.

If a command's outcome is unknown, preserve the indeterminate state and reconcile against receipts and trusted telemetry.

## 7. Ledger retention

Deduplication records must outlive the maximum supported redelivery and replay horizon for the corresponding contract. If event retention exceeds deduplication retention, replay could repeat old effects; this mismatch must be resolved explicitly.

## 8. Observability

Measure duplicate rate, deduplication conflicts, stale events, version gaps, external-effect uncertainty, and reconciliation backlog. Avoid high-cardinality event IDs as metric labels.

## 9. Testing

Inject duplicate delivery, concurrent duplicate processing, crash-after-commit, offset-commit failure, event ID collision, replay, and external provider timeouts. Verify that business effects occur at most once within the explicitly supported idempotency boundary.